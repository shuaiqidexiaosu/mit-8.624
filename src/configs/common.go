package configs

import "Mit-6.824/src/mr"

type (
	MapFunc    func(string, string) []mr.KeyValue
	ReduceFunc func(string, []string) string
)
