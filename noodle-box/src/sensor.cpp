#include "sensor.h"

#include <chrono>
#include <random>
#include <thread>

namespace noodle {

static uint64_t nowMs() {
    return static_cast<uint64_t>(
        std::chrono::duration_cast<std::chrono::milliseconds>(
            std::chrono::system_clock::now().time_since_epoch()
        ).count()
    );
}

SensorReader::SensorReader(uint32_t sensorId, int gridX, int gridY, int gridZ)
    : sensorId_(sensorId), gridX_(gridX), gridY_(gridY), gridZ_(gridZ), mock_(false) {}

bool SensorReader::read(SensorReading& out) {
    out.sensorId    = sensorId_;
    out.timestampMs = nowMs();
    out.gridX       = gridX_;
    out.gridY       = gridY_;
    out.gridZ       = gridZ_;

    if (mock_) {
        static std::mt19937 rng(42);
        std::normal_distribution<float> tDist(45.0f, 3.0f);
        std::normal_distribution<float> hDist(65.0f, 5.0f);
        out.temperatureC = tDist(rng);
        out.humidityPct  = hDist(rng);
        return true;
    }

    // TODO: integrate real hardware driver (e.g., Modbus RTU over RS485).
    out.temperatureC = NAN;
    out.humidityPct  = NAN;
    return false;
}

}  // namespace noodle
