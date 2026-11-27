package values_repository

import (
	"github.com/vitaly-bogdanov/key_value/internal/journal"
	"github.com/vitaly-bogdanov/key_value/internal/protocol"
)

type ValuesRepository struct {
	protocol *protocol.Protocol
	journal  *journal.Journal
}

// NewValuesRepository связывает протокол хранилища с журналом мутаций.
func NewValuesRepository(
	protocol *protocol.Protocol,
	journal *journal.Journal,
) *ValuesRepository {
	return &ValuesRepository{protocol: protocol, journal: journal}
}
