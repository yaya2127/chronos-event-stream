package schema

import (
	"errors"
	"strings"
)

type CompatibilityLevel string

const (
	CompatBackward CompatibilityLevel = "BACKWARD"
	CompatForward  CompatibilityLevel = "FORWARD"
	CompatFull     CompatibilityLevel = "FULL"
)

type Validator struct {
	reg *Registry
}

func NewValidator(reg *Registry) *Validator {
	return &Validator{reg: reg}
}

func (v *Validator) Register(subject string, stype SchemaType, def string) (*SchemaDefinition, error) {
	if strings.TrimSpace(def) == "" {
		return nil, errors.New("schema definition cannot be empty")
	}

	v.reg.mu.Lock()
	defer v.reg.mu.Unlock()

	defs := v.reg.schemas[subject]
	version := len(defs) + 1
	id := v.reg.nextID
	v.reg.nextID++

	schemaDef := &SchemaDefinition{
		ID:         id,
		Subject:    subject,
		Version:    version,
		Type:       stype,
		Definition: def,
	}

	v.reg.schemas[subject] = append(defs, schemaDef)
	v.reg.idMap[id] = schemaDef
	return schemaDef, nil
}
