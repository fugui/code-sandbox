cmake_minimum_required(VERSION 3.16)
project(demo_cpp_motion_ctrl LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

include_directories(${CMAKE_SOURCE_DIR} ${CMAKE_SOURCE_DIR}/include)

add_library(motion_ctrl_core
  motion/axis_controller.cpp
  motion/trajectory_planner.cpp
  motion/telemetry_worker.cpp
  sensor/laser_calibration.cpp
  sensor/frame_buffer.cpp
  sensor/packet_parser.cpp
  protocol/json_codec.cpp
  protocol/dispatch_table.cpp
  protocol/command_router.cpp
  config/loader.cpp
  config/validator.cpp
)
