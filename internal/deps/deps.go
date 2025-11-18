package deps

import "github.com/MaksimTP/test/internal/pgsql"

type Deps struct {
	PG *pgsql.Client
}
