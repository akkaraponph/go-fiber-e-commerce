package pgstore_test

import (
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/pgstore"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/commerce"
)

var _ commerce.AuditReader = pgstore.Store{}
var _ commerce.AuditWriter = pgstore.Store{}
