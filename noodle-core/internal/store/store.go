package store

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type Reading struct {
	BoxID        string  `json:"box_id"`
	SensorID     uint32  `json:"sensor_id"`
	TemperatureC float32 `json:"temperature_c"`
	HumidityPct  float32 `json:"humidity_pct"`
	TimestampMs  uint64  `json:"timestamp_ms"`
	GridX        int32   `json:"grid_x"`
	GridY        int32   `json:"grid_y"`
	GridZ        int32   `json:"grid_z"`
}

type Store struct {
	rdb *redis.Client
}

func New(addr, password string, db int) *Store {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	return &Store{rdb: rdb}
}

func (s *Store) Close() error {
	return s.rdb.Close()
}

func (s *Store) Ping(ctx context.Context) error {
	return s.rdb.Ping(ctx).Err()
}

func sensorLatestKey(boxID string, sensorID uint32) string {
	return fmt.Sprintf("noodle:box:%s:sensor:%d", boxID, sensorID)
}

func sensorTsKey(boxID string, sensorID uint32) string {
	return fmt.Sprintf("noodle:box:%s:sensor:%d:ts", boxID, sensorID)
}

func sensorsSetKey(boxID string) string {
	return fmt.Sprintf("noodle:box:%s:sensors", boxID)
}

func (s *Store) SaveReading(ctx context.Context, r *Reading) error {
	data, err := json.Marshal(r)
	if err != nil {
		return fmt.Errorf("marshal reading: %w", err)
	}

	pipe := s.rdb.TxPipeline()

	latestKey := sensorLatestKey(r.BoxID, r.SensorID)
	pipe.HSet(ctx, latestKey,
		"temperature_c", r.TemperatureC,
		"humidity_pct", r.HumidityPct,
		"timestamp_ms", r.TimestampMs,
		"grid_x", r.GridX,
		"grid_y", r.GridY,
		"grid_z", r.GridZ,
		"raw", string(data),
	)
	pipe.Expire(ctx, latestKey, 24*time.Hour)

	tsKey := sensorTsKey(r.BoxID, r.SensorID)
	pipe.ZAdd(ctx, tsKey, redis.Z{
		Score:  float64(r.TimestampMs),
		Member: string(data),
	})
	pipe.ZRemRangeByRank(ctx, tsKey, 0, -2000)
	pipe.Expire(ctx, tsKey, 24*time.Hour)

	pipe.SAdd(ctx, sensorsSetKey(r.BoxID), r.SensorID)
	pipe.Expire(ctx, sensorsSetKey(r.BoxID), 24*time.Hour)

	_, err = pipe.Exec(ctx)
	return err
}

func (s *Store) GetLatest(ctx context.Context, boxID string, sensorID uint32) (*Reading, error) {
	key := sensorLatestKey(boxID, sensorID)
	raw, err := s.rdb.HGet(ctx, key, "raw").Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var r Reading
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Store) ListSensors(ctx context.Context, boxID string) ([]uint32, error) {
	members, err := s.rdb.SMembers(ctx, sensorsSetKey(boxID)).Result()
	if err != nil {
		return nil, err
	}
	ids := make([]uint32, 0, len(members))
	for _, m := range members {
		id, err := strconv.ParseUint(m, 10, 32)
		if err != nil {
			continue
		}
		ids = append(ids, uint32(id))
	}
	return ids, nil
}

func (s *Store) GetAllLatest(ctx context.Context, boxID string) ([]*Reading, error) {
	ids, err := s.ListSensors(ctx, boxID)
	if err != nil {
		return nil, err
	}
	result := make([]*Reading, 0, len(ids))
	for _, id := range ids {
		r, err := s.GetLatest(ctx, boxID, id)
		if err != nil || r == nil {
			continue
		}
		result = append(result, r)
	}
	return result, nil
}

func (s *Store) GetHistory(ctx context.Context, boxID string, sensorID uint32, limit int64) ([]*Reading, error) {
	key := sensorTsKey(boxID, sensorID)
	members, err := s.rdb.ZRevRange(ctx, key, 0, limit-1).Result()
	if err != nil {
		return nil, err
	}
	result := make([]*Reading, 0, len(members))
	for _, m := range members {
		var r Reading
		if err := json.Unmarshal([]byte(m), &r); err != nil {
			continue
		}
		result = append(result, &r)
	}
	return result, nil
}

type SensorHistoryPoints struct {
	SensorID uint32
	Points   []Point
}

type Point struct {
	TimestampMs uint64
	HumidityPct float32
}

func (s *Store) GetAllHistoryWithin(ctx context.Context, boxID string, windowMs uint64) ([]SensorHistoryPoints, error) {
	ids, err := s.ListSensors(ctx, boxID)
	if err != nil {
		return nil, err
	}
	nowMs := uint64(time.Now().UnixMilli())
	cutoff := nowMs - windowMs

	var results []SensorHistoryPoints
	for _, id := range ids {
		key := sensorTsKey(boxID, id)
		members, err := s.rdb.ZRangeByScore(ctx, key, &redis.ZRangeBy{
			Min: fmt.Sprintf("%d", cutoff),
			Max: fmt.Sprintf("%d", nowMs),
		}).Result()
		if err != nil {
			continue
		}
		var points []Point
		for _, m := range members {
			var r Reading
			if err := json.Unmarshal([]byte(m), &r); err != nil {
				continue
			}
			points = append(points, Point{
				TimestampMs: r.TimestampMs,
				HumidityPct: r.HumidityPct,
			})
		}
		sort.Slice(points, func(i, j int) bool {
			return points[i].TimestampMs < points[j].TimestampMs
		})
		if len(points) > 0 {
			results = append(results, SensorHistoryPoints{SensorID: id, Points: points})
		}
	}
	return results, nil
}
