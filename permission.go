package permission

import (
	"github.com/Vitorpignataro/laravel-go-permission/migrations"
	laravel "go.laravel.com"
)

type Package struct{}

var _ laravel.Package = (*Package)(nil)

func New() *Package {
	return &Package{}
}

func (p *Package) Register(app *laravel.Registrar) error {
	app.Migrations(migrations.All...)

	return nil
}
