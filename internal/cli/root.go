package cli

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/seedpilot/seedpilot/internal/config"
	"github.com/seedpilot/seedpilot/internal/net"
	"github.com/seedpilot/seedpilot/internal/reseed"
	"github.com/seedpilot/seedpilot/internal/sitesearch"
	"github.com/seedpilot/seedpilot/internal/store"
	"github.com/seedpilot/seedpilot/internal/version"
)

func NewRootCmd() *cobra.Command {
	var cfgPath string

	root := &cobra.Command{
		Use:   "seedpilot",
		Short: "decentralized PT auto-reseeding tool",
	}
	root.PersistentFlags().StringVar(&cfgPath, "config", "config.yaml", "path to config file")

	root.AddCommand(newVersionCmd())

	configCmd := &cobra.Command{Use: "config", Short: "configuration utilities"}
	validateCmd := &cobra.Command{
		Use:   "validate",
		Short: "validate the configuration file",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cfgPath)
			if err != nil {
				return err
			}
			if err := cfg.Validate(); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), "config ok")
			return nil
		},
	}
	configCmd.AddCommand(validateCmd)
	root.AddCommand(configCmd)

	var noNetwork bool
	runCmd := &cobra.Command{
		Use:   "run",
		Short: "one-shot reseed pass",
		RunE: func(cmd *cobra.Command, args []string) error {
			app, cleanup, err := buildApp(cfgPath, noNetwork, cmd.OutOrStdout())
			if err != nil {
				return err
			}
			defer cleanup()
			return app.RunOnce(context.Background(), noNetwork)
		},
	}
	runCmd.Flags().BoolVar(&noNetwork, "no-network", false, "skip network matching, local backfill only")
	root.AddCommand(runCmd)

	serveCmd := &cobra.Command{
		Use:   "serve",
		Short: "run as resident daemon",
		RunE: func(cmd *cobra.Command, args []string) error {
			app, cleanup, err := buildApp(cfgPath, false, cmd.OutOrStdout())
			if err != nil {
				return err
			}
			defer cleanup()
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			cfg := app.Cfg()
			interval := time.Duration(cfg.Schedule.Interval)
			app.Logger().Info("serve starting", "interval", interval.String(), "network", cfg.Network.Enabled)
			return runServe(ctx, app, interval, app.Logger(), func(c context.Context) {
				if err := app.RunOnce(c, false); err != nil {
					app.Logger().Warn("pass failed", "err", err)
				}
			})
		},
	}
	root.AddCommand(serveCmd)

	return root
}

func buildApp(cfgPath string, noNetwork bool, out io.Writer) (*App, func(), error) {
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return nil, nil, fmt.Errorf("load config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, nil, fmt.Errorf("invalid config: %w", err)
	}
	app, err := NewApp(cfg, cfgPath)
	if err != nil {
		return nil, nil, err
	}
	app.out = out
	app.SetAcquirer(buildAcquirer(cfg, app.Logger()))
	cleanup := func() { _ = app.Close() }
	if !noNetwork && cfg.Network.Enabled {
		node, provider, nerr := buildNetwork(context.Background(), cfg, app.Logger(), app.Store())
		if nerr != nil {
			_ = app.Close()
			return nil, nil, nerr
		}
		app.SetMatcher(provider)
		prev := cleanup
		cleanup = func() { prev(); _ = node.Close() }
	}
	return app, cleanup, nil
}

func buildAcquirer(cfg *config.Config, logger *slog.Logger) *reseed.Acquirer {
	if len(cfg.Sites) == 0 {
		return nil
	}
	sites := make([]sitesearch.Searcher, 0, len(cfg.Sites))
	for _, sc := range cfg.Sites {
		s, err := sitesearch.NewSearcher(sc, nil)
		if err != nil {
			logger.Warn("skip site searcher", "site", sc.Name, "err", err)
			continue
		}
		sites = append(sites, s)
	}
	if len(sites) == 0 {
		return nil
	}
	return reseed.NewAcquirer(sites, logger)
}

func buildNetwork(ctx context.Context, cfg *config.Config, logger *slog.Logger, st *store.Store) (*net.Node, *net.Provider, error) {
	priv, err := net.LoadOrCreateIdentity(cfg.Node.IdentityFile)
	if err != nil {
		return nil, nil, fmt.Errorf("load identity: %w", err)
	}
	sk, err := net.NewServerKey(rand.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("psi server key: %w", err)
	}
	resolver := newMappingResolver(st, logger)
	node, err := net.NewNode(ctx, net.NodeConfig{
		ListenAddrs:   cfg.Network.ListenAddrs,
		Bootstrap:     cfg.Node.Bootstrap,
		Topic:         "seedpilot/records/v1",
		MaxQueryPeers: cfg.Network.MaxQueryPeers,
	}, priv, sk, resolver, logger)
	if err != nil {
		return nil, nil, fmt.Errorf("start network node: %w", err)
	}
	provider := net.NewProvider(node, sk, resolver, loadTrustedKeys(cfg.Network.TrustedKeysPath, logger), cfg.Network.MaxQueryPeers, logger)
	return node, provider, nil
}

const resolverLimit = 100000

type mappingResolver struct {
	st     *store.Store
	logger *slog.Logger
}

func newMappingResolver(st *store.Store, logger *slog.Logger) mappingResolver {
	return mappingResolver{st: st, logger: logger}
}

func (m mappingResolver) AllRecords(ctx context.Context) ([]net.Record, error) {
	rows, err := m.st.ListMappings(ctx, resolverLimit)
	if err != nil {
		return nil, err
	}
	out := make([]net.Record, 0, len(rows))
	for _, row := range rows {
		r, perr := recordFromMapping(row)
		if perr != nil {
			m.logger.Warn("skip undecodable mapping row", "err", perr)
			continue
		}
		out = append(out, r)
	}
	return out, nil
}

func recordFromMapping(m store.MappingRecord) (net.Record, error) {
	hashA, err := decodeHashBytes(m.HashA)
	if err != nil {
		return net.Record{}, err
	}
	hashB, err := decodeHashBytes(m.HashB)
	if err != nil {
		return net.Record{}, err
	}
	r := net.Record{HashA: hashA, HashB: hashB, Size: uint64(m.SizeBytes), Title: m.Title}
	if len(m.Sig) < ed25519.SignatureSize {
		return net.Record{}, fmt.Errorf("mapping %q: sig %d bytes, want >= %d", m.Title, len(m.Sig), ed25519.SignatureSize)
	}
	copy(r.Sig[:], m.Sig)
	return r, nil
}

const minInfoHashLen = 20

func decodeHashBytes(s string) ([]byte, error) {
	raw, err := hex.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("decode hash %q: %w", s, err)
	}
	if len(raw) < minInfoHashLen || len(raw)%2 != 0 {
		return nil, fmt.Errorf("hash %q: want at least %d bytes, got %d", s, minInfoHashLen, len(raw))
	}
	return raw, nil
}

func loadTrustedKeys(path string, logger *slog.Logger) []ed25519.PublicKey {
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			logger.Warn("read trusted keys failed", "path", path, "err", err)
		}
		return nil
	}
	var keys []ed25519.PublicKey
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		raw, derr := base64.StdEncoding.DecodeString(line)
		if derr != nil || len(raw) != ed25519.PublicKeySize {
			logger.Warn("skip invalid trusted key line")
			continue
		}
		keys = append(keys, ed25519.PublicKey(raw))
	}
	return keys
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "print version information",
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "seedpilot %s (%s)\n", version.Version, version.Commit)
			return err
		},
	}
}
