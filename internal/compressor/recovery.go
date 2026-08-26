package compressor

import "github.com/wyw14/cry-143/internal/pressure"

func Restore(p *pressure.Controller, value float64) { p.Recover(value) }
func Healthy(w *Worker) bool                        { return w != nil && w.pressure != nil && w.runs != nil }
