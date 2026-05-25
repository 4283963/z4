#include "serial_port.h"
#include "sensor.h"

#include <cassert>
#include <cmath>
#include <iostream>
#include <thread>

int main() {
    {
        noodle::SerialPort sp;
        assert(!sp.isOpen());
        assert(sp.device().empty());
        std::cout << "[PASS] SerialPort default state" << std::endl;
    }

    {
        noodle::SensorReader reader(42, 1, 2, 3);
        reader.setMock(true);
        noodle::SensorReading r;
        assert(reader.read(r));
        assert(r.sensorId == 42);
        assert(r.gridX == 1 && r.gridY == 2 && r.gridZ == 3);
        assert(!std::isnan(r.temperatureC));
        assert(!std::isnan(r.humidityPct));
        std::cout << "[PASS] SensorReader mock read" << std::endl;
    }

    {
        noodle::SensorReader reader(7);
        reader.setMock(false);
        noodle::SensorReading r;
        assert(!reader.read(r));
        std::cout << "[PASS] SensorReader real-read stub" << std::endl;
    }

    std::cout << "All tests passed." << std::endl;
    return 0;
}
