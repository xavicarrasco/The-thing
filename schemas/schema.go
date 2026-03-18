package schemas

import _ "embed"

//go:generate go run github.com/hamba/avro/v2/cmd/avrogen@v2.31.0 -pkg schemas -o temperature_event_gen.go temperature_event.avsc

//go:embed temperature_event.avsc
var TemperatureEventSchema string
