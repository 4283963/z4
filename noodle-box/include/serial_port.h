#ifndef NOODLE_BOX_SERIAL_PORT_H
#define NOODLE_BOX_SERIAL_PORT_H

#include <string>
#include <vector>
#include <cstdint>

namespace noodle {

class SerialPort {
public:
    enum BaudRate {
        B9600   = 9600,
        B19200  = 19200,
        B38400  = 38400,
        B57600  = 57600,
        B115200 = 115200
    };

    SerialPort();
    ~SerialPort();

    bool open(const std::string& device, BaudRate baud = B115200);
    void close();
    bool isOpen() const;

    int write(const std::vector<uint8_t>& data);
    int read(std::vector<uint8_t>& buffer, size_t maxLen, int timeoutMs = 1000);

    const std::string& device() const { return device_; }

private:
    int fd_;
    std::string device_;
};

}  // namespace noodle

#endif  // NOODLE_BOX_SERIAL_PORT_H
