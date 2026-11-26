package schema

import (
	"errors"
	"sync"
)

type SchemaType string

const (
	TypeJSON      SchemaType = "JSON"
	TypeProtobuf  SchemaType = "PROTOBUF"
	TypeAvro      SchemaType = "AVRO"
)

type SchemaDefinition struct {
	ID         uint32
	Subject    string
	Version    int
	Type       SchemaType
	Definition string
}

type Registry struct {
	mu      sync.RWMutex
	schemas map[string][]*SchemaDefinition
	idMap   map[uint32]*SchemaDefinition
	nextID  uint32
}

func NewRegistry() *Registry {
	return &Registry{
		schemas: make(map[string][]*SchemaDefinition),
		idMap:   make(map[uint32]*SchemaDefinition),
		nextID:  1,
	}
}
