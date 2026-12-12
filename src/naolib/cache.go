package naolib

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"golang.org/x/sync/singleflight"
	"google.golang.org/protobuf/proto"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	DB    *redis.Client
	group singleflight.Group
}

func (c *Cache) Ping(ctx context.Context) error {
	return c.DB.Ping(ctx).Err()
}

func (c *Cache) Get(ctx context.Context, key string, set func() (any, error)) (contents []byte, err error) {
	if contents, err = c.DB.Get(ctx, key).Bytes(); !errors.Is(err, redis.Nil) {
		return
	}

	val, err, _ := c.group.Do(key, set)
	if err != nil {
		return
	}

	contents = val.([]byte)

	return
}

func (c *Cache) StopMonitoring(ctx context.Context, stop string) (siri *SiriResponse, err error) {
	key := fmt.Sprintf("siri-lite;stop-monitoring;%s", stop)

	set := func() (contents any, err error) {
		if contents, err = c.DB.Get(ctx, key).Bytes(); !errors.Is(err, redis.Nil) {
			return
		}

		if contents, err = SiriLite("stop-monitoring", []string{"MonitoringRef=" + stop}); err != nil {
			return
		}

		err = c.DB.Set(ctx, key, contents, 30*time.Second).Err()
		return
	}

	contents, err := c.Get(ctx, key, set)
	if err != nil {
		return
	}

	siri = &SiriResponse{}
	err = json.Unmarshal(contents, siri)

	return
}

func (c *Cache) Alerts(ctx context.Context) (gtfs *FeedMessage, err error) {
	key := "gtfsrt;alerts"

	set := func() (contents any, err error) {
		if contents, err = c.DB.Get(ctx, key).Bytes(); !errors.Is(err, redis.Nil) {
			return
		}

		if contents, err = Gtfsrt("alerts"); err != nil {
			return
		}

		err = c.DB.Set(ctx, key, contents, 120*time.Second).Err()
		return
	}

	contents, err := c.Get(ctx, key, set)
	if err != nil {
		return
	}

	gtfs = &FeedMessage{}
	err = proto.Unmarshal(contents, gtfs)

	return
}
