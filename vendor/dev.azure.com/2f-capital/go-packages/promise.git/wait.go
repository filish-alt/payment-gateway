package promise

import "sync"

// RoutineWaitGroup is set to handle graceful shutdown of ongoing routines.
//
// DO NOT reassign it!
var RoutineWaitGroup = &sync.WaitGroup{}
