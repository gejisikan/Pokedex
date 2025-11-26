package pokedex

import (
	"github.com/gejisikan/Pokedex/internal/types"
)

type pokedex struct {
	Pokedex map[string]types.Pokemon
}

func NewPokedex() *pokedex {
	p := pokedex{Pokedex: map[string]types.Pokemon{}}
	return &p
}

func (p *pokedex) AddPokedex(key string, val types.Pokemon) {
	p.Pokedex[key] = val
}

func (p *pokedex) GetPokedex(key string) (types.Pokemon, bool) {
	val, ok := p.Pokedex[key]
	return val, ok
}
