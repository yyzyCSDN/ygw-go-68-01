package scan

import "baggagesort/internal/model"

type Reader struct {
	ID       string
	Line     string
	Position string
}

type ReaderRegistry struct {
	byID map[string]Reader
}

func NewReaderRegistry() *ReaderRegistry {
	return &ReaderRegistry{byID: make(map[string]Reader)}
}

func (r *ReaderRegistry) Register(reader Reader) {
	r.byID[reader.ID] = reader
}

func (r *ReaderRegistry) Get(id string) (Reader, error) {
	reader, ok := r.byID[id]
	if !ok {
		return Reader{}, model.ErrReaderNotFound
	}
	return reader, nil
}

func (r *ReaderRegistry) All() []Reader {
	rows := make([]Reader, 0, len(r.byID))
	for _, reader := range r.byID {
		rows = append(rows, reader)
	}
	return rows
}
