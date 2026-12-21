package rails

import (
	"github.com/DanielFasel/sporecaster/internal/spore"
)

type Checker struct{}

func (c Checker) Run(s *spore.Spore, root string) []spore.Result {
	return nil
}
