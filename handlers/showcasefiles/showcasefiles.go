package showcasefiles

import (
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	sc, err := model.FromRoute[models.Showcase](r, "showcase")
	if err != nil {
		return web.Fail(err)
	}
	if sc.ThumbnailPath == nil || *sc.ThumbnailPath == "" {
		return web.Abort(404)
	}
	return web.DiskFile(storage.From(r), *sc.ThumbnailPath)
}
