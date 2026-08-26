package service

import (
	"github.com/wyw14/cry-143/internal/compressor"
	"github.com/wyw14/cry-143/internal/journal"
	"github.com/wyw14/cry-143/internal/launcher"
	"github.com/wyw14/cry-143/internal/permit"
	"github.com/wyw14/cry-143/internal/pressure"
	"github.com/wyw14/cry-143/internal/receiver"
	"github.com/wyw14/cry-143/internal/route"
	"github.com/wyw14/cry-143/internal/run"
	"github.com/wyw14/cry-143/internal/tracker"
	"github.com/wyw14/cry-143/internal/valve"
	"sync"
)

type Runtime struct {
	Runs       *run.Store
	Routes     *route.Coordinator
	Tracker    *tracker.Coordinator
	Lineage    *tracker.SourceLineage
	Journal    *journal.Store
	Pressure   *pressure.Controller
	Permits    *permit.Evaluator
	Launcher   *launcher.Controller
	Valves     *valve.Controller
	Receiver   *receiver.Controller
	Compressor *compressor.Worker
	mu         sync.Mutex
	control    *ControlState
}

func NewRuntime() *Runtime {
	runs := run.NewStore()
	routes := route.NewCoordinator()
	tracks := tracker.NewCoordinator()
	lineage := tracker.NewSourceLineage()
	journalStore := journal.NewStore()
	p := pressure.NewController()
	permits := permit.NewEvaluator()
	launch := launcher.NewController(p, permits)
	valves := valve.NewController(p)
	recv := receiver.NewController()
	worker := compressor.NewWorker(p, runs)
	return &Runtime{Runs: runs, Routes: routes, Tracker: tracks, Lineage: lineage, Journal: journalStore, Pressure: p, Permits: permits, Launcher: launch, Valves: valves, Receiver: recv, Compressor: worker, control: defaultControlState()}
}
