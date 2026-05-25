package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	noodlehttp "noodle-core/internal/http"
	"noodle-core/internal/serial"
	"noodle-core/internal/store"

	"noodle-core/internal/config"
)

func main() {
	cfg := config.Default()

	flag.StringVar(&cfg.BoxID, "box-id", cfg.BoxID, "drying box identifier")
	flag.StringVar(&cfg.SerialDev, "serial-dev", cfg.SerialDev, "serial device path")
	flag.IntVar(&cfg.Baud, "baud", cfg.Baud, "serial baud rate")
	flag.StringVar(&cfg.RedisAddr, "redis-addr", cfg.RedisAddr, "redis address")
	flag.StringVar(&cfg.RedisPass, "redis-pass", cfg.RedisPass, "redis password")
	flag.IntVar(&cfg.RedisDB, "redis-db", cfg.RedisDB, "redis db index")
	flag.StringVar(&cfg.HTTPAddr, "http-addr", cfg.HTTPAddr, "http listen address")
	flag.Parse()

	st := store.New(cfg.RedisAddr, cfg.RedisPass, cfg.RedisDB)
	defer st.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := st.Ping(ctx); err != nil {
		log.Printf("[warn] redis not ready: %v", err)
	} else {
		log.Println("[noodle-core] connected to redis:", cfg.RedisAddr)
	}

	sensorReader := serial.NewReader(cfg.SerialDev, cfg.Baud)
	go func() {
		err := sensorReader.ReadLoop(ctx, func(rd serial.Reading) {
			sr := &store.Reading{
				BoxID:        cfg.BoxID,
				SensorID:     rd.SensorID,
				TemperatureC: rd.TemperatureC,
				HumidityPct:  rd.HumidityPct,
				TimestampMs:  rd.TimestampMs,
				GridX:        rd.GridX,
				GridY:        rd.GridY,
				GridZ:        rd.GridZ,
			}
			if err := st.SaveReading(ctx, sr); err != nil {
				log.Printf("[noodle-core] save error: %v", err)
			} else {
				log.Printf("[noodle-core] saved sensor=%d t=%.2f h=%.2f",
					rd.SensorID, rd.TemperatureC, rd.HumidityPct)
			}
		})
		if err != nil && err != context.Canceled {
			log.Printf("[noodle-core] serial reader stopped: %v", err)
		}
	}()
	defer sensorReader.Close()

	mux := http.NewServeMux()
	h := noodlehttp.NewHandler(cfg.BoxID, st)
	h.Register(mux)

	server := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: withCORS(mux),
	}
	go func() {
		log.Println("[noodle-core] http listening on", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("[noodle-core] http error: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	log.Println("[noodle-core] shutting down...")
	cancel()
	_ = server.Close()
	fmt.Println("done.")
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
