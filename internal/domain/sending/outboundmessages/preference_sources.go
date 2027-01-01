package outboundmessages

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// DestinationHistory is what was sent to one Destination on one Channel.
type DestinationHistory struct {
	// Sources are the Sending sources recorded for it.
	Sources []sendingsource.Source
	// Automations are the Automations that sent to it, whatever Sending source the message was sent
	// under: under a Topic (ADR 0276) the source is the Topic and the Automation is the sender the
	// Preference page lists beneath it. One may be named more than once.
	Automations []int64
}

// DestinationHistory reads the DestinationHistory of the Destination on this Channel.
func (m *Messages) DestinationHistory(ctx context.Context, s *scoped.Scoped, channel channels.Channel, destination string) (DestinationHistory, error) {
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
		return DestinationHistory{}, fmt.Errorf("read the destination's sending sources: %w", err)
	}
	history := DestinationHistory{Sources: make([]sendingsource.Source, 0, len(rows))}
	for _, row := range rows {
		// Automation is an owning entity on some rows even when it is not the Sending source.
		id := row.AutomationID
		if id != nil {
			history.Automations = append(history.Automations, *id)
		}
		if row.SendingSource != sendingsource.KindAutomation {
			id = nil
		}
		topicID := row.TopicID
		if row.SendingSource != sendingsource.KindTopic {
			topicID = nil
		}
		source, err := sendingsource.Of(row.SendingSource, id, topicID)
		if err != nil {
			return DestinationHistory{}, fmt.Errorf("read the message's sending source: %w", err)
		}
		history.Sources = append(history.Sources, source)
	}
	return history, nil
}
