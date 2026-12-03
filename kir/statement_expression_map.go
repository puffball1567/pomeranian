package kir

import "slices"

// mapStatementExpressions maps a statement's own values without writing into
// the input slices. The caller handles nested bodies and their scopes.
func mapStatementExpressions(s Statement, apply func(Expression) Expression) Statement {
	for _, field := range []**Expression{&s.Value, &s.Condition, &s.Index} {
		if *field != nil {
			value := apply(**field)
			*field = &value
		}
	}
	s.Indices = slices.Clone(s.Indices)
	for i := range s.Indices {
		s.Indices[i] = apply(s.Indices[i])
	}
	s.Path = slices.Clone(s.Path)
	for i := range s.Path {
		if s.Path[i].Index != nil {
			value := apply(*s.Path[i].Index)
			s.Path[i].Index = &value
		}
	}
	s.Cases = slices.Clone(s.Cases)
	for i := range s.Cases {
		values := slices.Clone(s.Cases[i].Values)
		for j := range values {
			values[j] = apply(values[j])
		}
		s.Cases[i].Values = values
	}
	return s
}
