package web

import "go.uber.org/fx"

func AsRoute(constructor any, group string) any {
	return fx.Annotate(
		constructor,
		fx.As(new(Endpoint)),
		fx.ResultTags(`group:"`+group+`"`),
	)
}
