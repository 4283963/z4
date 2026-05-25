cmake_minimum_required(VERSION 3.16)
project(noodle_box LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)

add_executable(noodle-box
    src/main.cpp
    src/serial_port.cpp
    src/sensor.cpp
)

target_include_directories(noodle-box PRIVATE include)

find_package(Threads REQUIRED)
target_link_libraries(noodle-box PRIVATE Threads::Threads)

enable_testing()
add_executable(noodle-box-tests
    tests/serial_port_test.cpp
    src/serial_port.cpp
    src/sensor.cpp
)
target_include_directories(noodle-box-tests PRIVATE include)
target_link_libraries(noodle-box-tests PRIVATE Threads::Threads)
add_test(NAME noodle-box-tests COMMAND noodle-box-tests)
