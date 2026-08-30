# Logger
## What is it?
It's a wrapper of zap that used [our log format](https://c.yadro.com/display/KOS/KVADRACLOUD%3A+Architecture).

**Important: this realization does not implement request ID (used 0)**

## Usage

Before using you must

- Use ```logger.SetProductionLogger()``` or ```logger.SetDebugLogger()```. Default: DebugLogger
- Set your service name using ```logger.SetServiceName()```. Default: service_name_not_set

Example of using in your service

```go
if isDebug() {
	logger.SetDebugLogger()
} else {
	logger.SetProductionLogger()
}

logger.SetServiceName("my_service_name")
```

For using logger you can use ```logger.*``` anywhere.

## Helpers
You can use ConcatAttributes with some static attributes
```go
attributes := []any{
	logger.DeviceIDLabel, deviceID.String(),
}

logger.Info(ctx, "test msg",
	logger.ConcatAttributes(
		attributes, 
		"some-label", "some value",
		"some-label2", "some value",
	)...,
)

logger.Warn(ctx, "test msg",
	logger.ConcatAttributes(
		attributes, 
		"some-label3", "some value",
		"some-label4", "some value",
	)...,
)

// possible nil as attributes for some cases
logger.Info(ctx, "test msg",
	logger.ConcatAttributes(
		nil, 
		"some-label", "some value",
		"some-label2", "some value",
	)...,
)
```