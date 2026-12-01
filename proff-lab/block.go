package block

import "runtime"

func enableLocks() {
	runtime.SetBlockProfileRate(1)     // включить Block profile
	runtime.SetMutexProfileFraction(1) // включить Mutex profile
}
