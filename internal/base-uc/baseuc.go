package baseuc

import (
	"github.com/MaksimTP/test/internal/deps"
	"github.com/MaksimTP/test/pkg/models"
)

type UseCase struct {
	deps *deps.Deps
}

func New(deps *deps.Deps) *UseCase {
	return &UseCase{
		deps: deps,
	}
}

func (s *UseCase) GetAll(value int) ([]int, error) {
	s.deps.PG.CreateNumber(models.Number{
		Value: value,
	})

	resp := []int{}

	nums, err := s.deps.PG.GetAllNumbers()
	if err != nil {
		return resp, err
	}

	for i := range nums {
		resp = append(resp, nums[i].Value)
	}

	return resp, nil
}
