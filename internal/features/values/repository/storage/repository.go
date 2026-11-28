package values_repository

import (
	"github.com/vitaly-bogdanov/key_value/internal/journal"
	"github.com/vitaly-bogdanov/key_value/internal/protocol"
	"github.com/vitaly-bogdanov/key_value/internal/pubsub"
)

type ValuesRepository struct {
	protocol *protocol.Protocol
	journal  *journal.Journal
	hub      *pubsub.Broker
}

// NewValuesRepository связывает протокол хранилища с журналом мутаций и подписками.
func NewValuesRepository(
	protocol *protocol.Protocol,
	journal *journal.Journal,
	hub *pubsub.Broker,
) *ValuesRepository {
	return &ValuesRepository{protocol: protocol, journal: journal, hub: hub}
}
