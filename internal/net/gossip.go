package net

import (
	"context"
	"errors"
)

func (n *Node) PublishRecord(ctx context.Context, r Record) error {
	if n.topicHandle == nil {
		return errors.New("gossip not configured")
	}
	return n.topicHandle.Publish(ctx, r.Marshal())
}

func (n *Node) StartGossip(ctx context.Context, sink func(context.Context, Record)) {
	if n.topicHandle == nil {
		return
	}
	sub, err := n.topicHandle.Subscribe()
	if err != nil {
		n.logger.Warn("subscribe failed", "err", err)
		return
	}
	go func() {
		defer sub.Cancel()
		for {
			msg, err := sub.Next(ctx)
			if err != nil {
				return
			}
			if msg.ReceivedFrom == n.host.ID() {
				continue
			}
			r, err := UnmarshalRecord(msg.Data)
			if err != nil || r.Validate() != nil {
				continue
			}
			sink(ctx, r)
		}
	}()
}
