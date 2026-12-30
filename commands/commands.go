package commands

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/schedule"
)

var All = []laravel.Command{}

func Schedule(_ context.Context, _ *schedule.Schedule) {}
