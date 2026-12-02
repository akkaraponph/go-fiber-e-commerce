package repository_test

import (
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/repository"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/commerce"
)

var _ commerce.AuditReader = repository.Store{}
var _ commerce.AuditWriter = repository.Store{}
