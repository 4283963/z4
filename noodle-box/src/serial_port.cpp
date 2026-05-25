#include "serial_port.h"

#include <unistd.h>
#include <fcntl.h>
#include <termios.h>
#include <cstring>
#include <stdexcept>
#include <system_error>

namespace noodle {

SerialPort::SerialPort() : fd_(-1) {}

SerialPort::~SerialPort() {
    close();
}

static speed_t baudToSpeed(SerialPort::BaudRate baud) {
    switch (baud) {
        case SerialPort::B9600:   return B9600;
        case SerialPort::B19200:  return B19200;
        case SerialPort::B38400:  return B38400;
        case SerialPort::B57600:  return B57600;
        case SerialPort::B115200: return B115200;
        default:                  return B115200;
    }
}

bool SerialPort::open(const std::string& device, BaudRate baud) {
    fd_ = ::open(device.c_str(), O_RDWR | O_NOCTTY | O_NDELAY);
    if (fd_ < 0) return false;

    fcntl(fd_, F_SETFL, 0);

    struct termios tty;
    std::memset(&tty, 0, sizeof(tty));
    if (tcgetattr(fd_, &tty) != 0) {
        ::close(fd_);
        fd_ = -1;
        return false;
    }

    cfsetospeed(&tty, baudToSpeed(baud));
    cfsetispeed(&tty, baudToSpeed(baud));

    tty.c_cflag = (tty.c_cflag & ~CSIZE) | CS8;
    tty.c_cflag &= ~PARENB;
    tty.c_cflag &= ~CSTOPB;
    tty.c_cflag &= ~CRTSCTS;
    tty.c_cflag |= CLOCAL | CREAD;

    tty.c_iflag &= ~(IGNBRK | BRKINT | PARMRK | ISTRIP |
                      INLCR  | IGNCR  | ICRNL  | IXON);

    tty.c_oflag &= ~OPOST;
    tty.c_lflag &= ~(ECHO | ECHONL | ICANON | ISIG | IEXTEN);

    tty.c_cc[VMIN]  = 0;
    tty.c_cc[VTIME] = 10;

    tcflush(fd_, TCIOFLUSH);
    if (tcsetattr(fd_, TCSANOW, &tty) != 0) {
        ::close(fd_);
        fd_ = -1;
        return false;
    }

    device_ = device;
    return true;
}

void SerialPort::close() {
    if (fd_ >= 0) {
        ::close(fd_);
        fd_ = -1;
    }
}

bool SerialPort::isOpen() const {
    return fd_ >= 0;
}

int SerialPort::write(const std::vector<uint8_t>& data) {
    if (!isOpen()) return -1;
    return static_cast<int>(::write(fd_, data.data(), data.size()));
}

int SerialPort::read(std::vector<uint8_t>& buffer, size_t maxLen, int timeoutMs) {
    if (!isOpen()) return -1;
    buffer.resize(maxLen);
    fd_set set;
    struct timeval tv;
    tv.tv_sec  = timeoutMs / 1000;
    tv.tv_usec = (timeoutMs % 1000) * 1000;

    FD_ZERO(&set);
    FD_SET(fd_, &set);

    int ret = ::select(fd_ + 1, &set, nullptr, nullptr, &tv);
    if (ret <= 0) return ret;

    ssize_t n = ::read(fd_, buffer.data(), maxLen);
    if (n < 0) return -1;
    buffer.resize(static_cast<size_t>(n));
    return static_cast<int>(n);
}

}  // namespace noodle
