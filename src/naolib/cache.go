package naolib

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/valkey-io/valkey-go"
	"golang.org/x/sync/singleflight"
	"google.golang.org/protobuf/proto"
)

type Cache struct {
	DB    valkey.Client
	group singleflight.Group
}

func (c *Cache) Ping(ctx context.Context) error {
	return c.DB.Do(ctx, c.DB.B().Ping().Build()).Error()
}

func (c *Cache) Get(ctx context.Context, key string, set func() (any, error)) (contents []byte, err error) {
	if contents, err = c.DB.Do(ctx, c.DB.B().Get().Key(key).Build()).AsBytes(); !valkey.IsValkeyNil(err) {
		return
	}

	val, err, _ := c.group.Do(key, set)
	if err != nil {
		return
	}

	return val.([]byte), nil
}

func (c *Cache) StopMonitoring(ctx context.Context, stop string) (siri *SiriResponse, err error) {
	key := fmt.Sprintf("siri-lite;stop-monitoring;%s", stop)

	set := func() (contents any, err error) {
		if contents, err = c.DB.Do(ctx, c.DB.B().Get().Key(key).Build()).AsBytes(); !valkey.IsValkeyNil(err) {
			return
		}

		if contents, err = SiriLite("stop-monitoring", []string{"MonitoringRef=" + stop}); err != nil {
			return
		}

		err = c.DB.Do(ctx, c.DB.B().Set().Key(key).Value(valkey.BinaryString(contents.([]byte))).Ex(30*time.Second).Build()).Error()

		return
	}

	contents, err := c.Get(ctx, key, set)
	if err != nil {
		return nil, err
	}

	siri = &SiriResponse{}
	err = json.Unmarshal(contents, siri)

	return
}

func (c *Cache) Alerts(ctx context.Context) (gtfs *FeedMessage, err error) {
	key := "gtfsrt;alerts"

	set := func() (contents any, err error) {
		if contents, err = c.DB.Do(ctx, c.DB.B().Get().Key(key).Build()).AsBytes(); !valkey.IsValkeyNil(err) {
			return
		}

		if contents, err = Gtfsrt("alerts"); err != nil {
			return
		}

		err = c.DB.Do(ctx, c.DB.B().Set().Key(key).Value(valkey.BinaryString(contents.([]byte))).Ex(120*time.Second).Build()).Error()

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
