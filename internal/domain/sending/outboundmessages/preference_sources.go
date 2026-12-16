package outboundmessages

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// DestinationSources reads the Sending sources recorded for the Destination on this Channel.
func (m *Module) DestinationSources(ctx context.Context, s *ent.Scoped, channel channels.Channel, destination string) ([]sendingsource.Source, error) {
	var rows []struct {
		SendingSource sendingsource.Kind `json:"sending_source"`
		AutomationID  *int64             `json:"automation_id"`
		TopicID       *int64             `json:"topic_id"`
	}
	err := s.OutboundMessage().Query().Where(
		outboundmessage.ChannelEQ(channel), outboundmessage.DestinationEQ(destination),
		outboundmessage.SendingSourceNotNil(), outboundmessage.SentAtNotNil(),
	).GroupBy(outboundmessage.FieldSendingSource, outboundmessage.FieldAutomationID, outboundmessage.FieldTopicID).Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("read the destination's sending sources: %w", err)
	}
	sources := make([]sendingsource.Source, 0, len(rows))
	for _, row := range rows {
		// Automation is an owning entity on some rows even when it is not the Sending source.
		id := row.AutomationID
		if row.SendingSource != sendingsource.KindAutomation {
			id = nil
		}
		topicID := row.TopicID
		if row.SendingSource != sendingsource.KindTopic {
			topicID = nil
		}
		source, err := sendingsource.Of(row.SendingSource, id, topicID)
		if err != nil {
			return nil, fmt.Errorf("read the message's sending source: %w", err)
		}
		sources = append(sources, source)
	}
	return sources, nil
}

// DestinationAutomations reads the Automations that sent a message to the Destination on this
// Channel, whatever Sending source the message was sent under: under a Topic (ADR 0276) the source
// is the Topic and the Automation is the sender the Preference page lists beneath it.
func (m *Module) DestinationAutomations(ctx context.Context, s *ent.Scoped, channel channels.Channel, destination string) ([]int64, error) {
	var rows []struct {
		AutomationID int64 `json:"automation_id"`
	}
	err := s.OutboundMessage().Query().Where(
		outboundmessage.ChannelEQ(channel), outboundmessage.DestinationEQ(destination),
		outboundmessage.AutomationIDNotNil(), outboundmessage.SendingSourceNotNil(), outboundmessage.SentAtNotNil(),
	).GroupBy(outboundmessage.FieldAutomationID).Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("read the destination's sending automations: %w", err)
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.AutomationID)
	}
	return ids, nil
}
