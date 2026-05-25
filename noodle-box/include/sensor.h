#ifndef NOODLE_BOX_SENSOR_H
#define NOODLE_BOX_SENSOR_H

#include <cstdint>
#include <string>

namespace noodle {

struct SensorReading {
    uint32_t sensorId;
    float temperatureC;
    float humidityPct;
    uint64_t timestampMs;
    int gridX;
    int gridY;
    int gridZ;
};

class SensorReader {
public:
    explicit SensorReader(uint32_t sensorId, int gridX = 0, int gridY = 0, int gridZ = 0);

    bool read(SensorReading& out);

    void setMock(bool enabled) { mock_ = enabled; }

private:
    uint32_t sensorId_;
    int gridX_;
    int gridY_;
    int gridZ_;
    bool mock_;
};

}  // namespace noodle

#endif  // NOODLE_BOX_SENSOR_H
