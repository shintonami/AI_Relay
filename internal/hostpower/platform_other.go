//go:build !linux && !darwin && !windows

package hostpower

import "context"

func configurePlatform(c *Controller) {
	c.acquire = func() (*inhibitor, error) { return nil, ErrUnsupported }
	c.readDisplay = func(context.Context) (*Display, error) { return nil, ErrUnsupported }
	c.readSleep = func(context.Context) (*SleepSettings, error) { return nil, ErrUnsupported }
}
