package launcher

import (
	"github.com/wyw14/cry-143/internal/model"
	"github.com/wyw14/cry-143/internal/permit"
	"github.com/wyw14/cry-143/internal/pressure"
	"sync"
)

type Controller struct {
	mu       sync.Mutex
	current  model.CommandReceipt
	pressure *pressure.Controller
	permits  *permit.Evaluator
}

func NewController(p *pressure.Controller, e *permit.Evaluator) *Controller {
	return &Controller{pressure: p, permits: e}
}
