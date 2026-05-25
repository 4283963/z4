#include "serial_port.h"
#include "sensor.h"

#include <chrono>
#include <csignal>
#include <cstring>
#include <iostream>
#include <string>
#include <thread>
#include <vector>
#include <cstdint>
#include <getopt.h>

using noodle::SerialPort;
using noodle::SensorReader;
using noodle::SensorReading;

static volatile bool g_running = true;

static void onSignal(int) {
    g_running = false;
}

#pragma pack(push, 1)
struct ReportFrame {
    uint8_t  magic[4];
    uint32_t sensorId;
    float    temperatureC;
    float    humidityPct;
    uint64_t timestampMs;
    int32_t  gridX;
    int32_t  gridY;
    int32_t  gridZ;
    uint16_t checksum;
};
#pragma pack(pop)

static uint16_t calcChecksum(const uint8_t* data, size_t len) {
    uint32_t sum = 0;
    for (size_t i = 0; i < len; ++i) sum += data[i];
    return static_cast<uint16_t>(sum & 0xFFFF);
}

static void printUsage(const char* prog) {
    std::cerr
        << "Usage: " << prog << " [options]\n"
        << "  --device <path>    serial device (default /dev/ttyUSB0)\n"
        << "  --baud   <rate>    baud rate (default 115200)\n"
        << "  --sensor <id>      sensor id (default 1)\n"
        << "  --gx <int> --gy <int> --gz <int>   grid position (default 0,0,0)\n"
        << "  --interval <ms>    sampling interval ms (default 5000)\n"
        << "  --mock             generate synthetic data\n"
        << "  --help             show this\n";
}

int main(int argc, char** argv) {
    std::string device = "/dev/ttyUSB0";
    int baud = 115200;
    uint32_t sensorId = 1;
    int gx = 0, gy = 0, gz = 0;
    int intervalMs = 5000;
    bool mock = false;

    static struct option longOpts[] = {
        {"device",   required_argument, nullptr, 'd'},
        {"baud",     required_argument, nullptr, 'b'},
        {"sensor",   required_argument, nullptr, 's'},
        {"gx",       required_argument, nullptr, 'x'},
        {"gy",       required_argument, nullptr, 'y'},
        {"gz",       required_argument, nullptr, 'z'},
        {"interval", required_argument, nullptr, 'i'},
        {"mock",     no_argument,       nullptr, 'm'},
        {"help",     no_argument,       nullptr, 'h'},
        {nullptr, 0, nullptr, 0}
    };

    int opt;
    while ((opt = getopt_long(argc, argv, "d:b:s:x:y:z:i:mh", longOpts, nullptr)) != -1) {
        switch (opt) {
            case 'd': device   = optarg; break;
            case 'b': baud     = std::atoi(optarg); break;
            case 's': sensorId = static_cast<uint32_t>(std::stoul(optarg)); break;
            case 'x': gx       = std::atoi(optarg); break;
            case 'y': gy       = std::atoi(optarg); break;
            case 'z': gz       = std::atoi(optarg); break;
            case 'i': intervalMs = std::atoi(optarg); break;
            case 'm': mock = true; break;
            case 'h': printUsage(argv[0]); return 0;
            default:  printUsage(argv[0]); return 1;
        }
    }

    signal(SIGINT,  onSignal);
    signal(SIGTERM, onSignal);

    SerialPort port;
    SerialPort::BaudRate rate = SerialPort::B115200;
    switch (baud) {
        case 9600:   rate = SerialPort::B9600;   break;
        case 19200:  rate = SerialPort::B19200;  break;
        case 38400:  rate = SerialPort::B38400;  break;
        case 57600:  rate = SerialPort::B57600;  break;
        default:     rate = SerialPort::B115200; break;
    }

    if (!port.open(device, rate)) {
        std::cerr << "[noodle-box] Failed to open " << device << std::endl;
        return 2;
    }
    std::cout << "[noodle-box] Opened " << device << " @ " << baud
              << "  sensorId=" << sensorId
              << "  grid=(" << gx << "," << gy << "," << gz << ")"
              << "  interval=" << intervalMs << "ms"
              << (mock ? "  [MOCK]" : "")
              << std::endl;

    SensorReader reader(sensorId, gx, gy, gz);
    reader.setMock(mock);

    while (g_running) {
        SensorReading reading;
        if (!reader.read(reading)) {
            std::this_thread::sleep_for(std::chrono::milliseconds(intervalMs));
            continue;
        }

        ReportFrame frame;
        std::memset(&frame, 0, sizeof(frame));
        frame.magic[0] = 'N'; frame.magic[1] = 'D'; frame.magic[2] = 'L'; frame.magic[3] = 'E';
        frame.sensorId      = reading.sensorId;
        frame.temperatureC  = reading.temperatureC;
        frame.humidityPct   = reading.humidityPct;
        frame.timestampMs   = reading.timestampMs;
        frame.gridX         = reading.gridX;
        frame.gridY         = reading.gridY;
        frame.gridZ         = reading.gridZ;
        frame.checksum      = calcChecksum(
            reinterpret_cast<const uint8_t*>(&frame),
            offsetof(ReportFrame, checksum)
        );

        std::vector<uint8_t> payload(reinterpret_cast<uint8_t*>(&frame),
                                     reinterpret_cast<uint8_t*>(&frame) + sizeof(frame));
        int written = port.write(payload);
        if (written < 0) {
            std::cerr << "[noodle-box] Serial write failed" << std::endl;
        } else {
            std::cout << "[noodle-box] sent: t=" << reading.temperatureC
                      << "C  h=" << reading.humidityPct
                      << "%  sensor=" << reading.sensorId << std::endl;
        }

        std::this_thread::sleep_for(std::chrono::milliseconds(intervalMs));
    }

    port.close();
    std::cout << "[noodle-box] stopped." << std::endl;
    return 0;
}
