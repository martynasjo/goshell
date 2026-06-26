package variables

import "unicode"

type Registry struct {
	vars map[string]string
}

func NewRegistry() *Registry {
	return &Registry{vars: make(map[string]string)}
}

func (r *Registry) Set(name, value string) {
	r.vars[name] = value
}

func (r *Registry) Get(name string) (string, bool) {
	v, ok := r.vars[name]
	return v, ok
}

func (r *Registry) List() map[string]string {
	return r.vars
}

func IsValidName(name string) bool {
	if name == "" {
		return false
	}
	for i, r := range name {
		if !IsValidNameRune(r, i == 0) {
			return false
		}
	}
	return true
}

func IsValidNameRune(r rune, first bool) bool {
	if unicode.IsLetter(r) || r == '_' {
		return true
	}

	if !first && unicode.IsDigit(r) {
		return true
	}

	return false
}
