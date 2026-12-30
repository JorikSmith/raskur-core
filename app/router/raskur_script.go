//go:build raskur

package router

import (
	"github.com/xtls/xray-core/app/routing"
	"github.com/xtls/xray-core/common"
	"github.com/xtls/xray-core/common/errors"
)

type scriptEngine struct{}

func newScriptEngine(string) (*scriptEngine, error) {
	return nil, errors.New("routing scripts are not available in raskur-core")
}

func (*scriptEngine) start(*Router) error { return nil }

func (*scriptEngine) close() {}

func (*scriptEngine) pickRoute(routing.Context) (routing.Route, error) {
	return nil, common.ErrNoClue
}
