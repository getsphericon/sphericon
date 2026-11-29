package releasehost

import "context"

// GitHub is the outside party's adapter in infrastructure.
type GitHub struct{}

func (*GitHub) Latest(ctx context.Context) (string, error) { return "", nil }
