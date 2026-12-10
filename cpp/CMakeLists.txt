cmake_minimum_required(VERSION 3.20)
project(qorouter_cpp LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 23)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)

add_library(probe_engine STATIC
  probe_engine.cpp
)

target_include_directories(probe_engine PUBLIC ${CMAKE_CURRENT_SOURCE_DIR})

add_executable(local_probe local_probe.cpp)
target_link_libraries(local_probe PRIVATE probe_engine)

add_executable(scaler_demo scaler_demo.cpp)
target_link_libraries(scaler_demo PRIVATE probe_engine)

# ------------------------------------------------------------------ gRPC client
# A system-wide gRPC install is preferred. When none is available we fall back
# to the user-local prefix populated by `make cpp-deps`, which unpacks the Arch
# gRPC, protobuf and OpenSSL packages without requiring root.
set(QOROUTER_DEPS_PREFIX "$ENV{HOME}/.local/share/qorouter/deps/prefix/usr"
    CACHE PATH "User-local gRPC/protobuf prefix installed by make cpp-deps")

find_package(gRPC CONFIG QUIET)
if(NOT gRPC_FOUND AND EXISTS "${QOROUTER_DEPS_PREFIX}/lib/cmake/grpc/gRPCConfig.cmake")
  list(PREPEND CMAKE_PREFIX_PATH "${QOROUTER_DEPS_PREFIX}")
  find_package(gRPC CONFIG QUIET)
endif()

if(NOT gRPC_FOUND)
  message(STATUS "gRPC not found, skipping client (run `make cpp-deps` to install it without root)")
  return()
endif()

# gRPC's config already pulled in the protobuf release it was built against, so
# reusing that same package keeps headers, runtime and protoc in lockstep.
if(NOT TARGET protobuf::libprotobuf)
  find_package(Protobuf CONFIG QUIET)
endif()
if(NOT TARGET protobuf::libprotobuf)
  message(STATUS "protobuf CMake package not found, skipping client")
  return()
endif()

# find_package(Protobuf) records the location under the spelling it was called
# with, so accept both spellings before deriving the package prefix.
if(Protobuf_DIR)
  set(_qo_protobuf_dir "${Protobuf_DIR}")
elseif(protobuf_DIR)
  set(_qo_protobuf_dir "${protobuf_DIR}")
else()
  message(STATUS "protobuf package location unknown, skipping client")
  return()
endif()

get_filename_component(_qo_grpc_prefix "${gRPC_DIR}/../../.." ABSOLUTE)
get_filename_component(_qo_protobuf_prefix "${_qo_protobuf_dir}/../../.." ABSOLUTE)

find_program(QOROUTER_PROTOC NAMES protoc HINTS "${_qo_protobuf_prefix}/bin")
if(NOT QOROUTER_PROTOC)
  message(STATUS "protoc not found, skipping client")
  return()
endif()

if(NOT TARGET gRPC::grpc_cpp_plugin)
  message(STATUS "grpc_cpp_plugin target not found, skipping client")
  return()
endif()

# The unpacked packages keep their shared objects in the prefix, so protoc and
# the gRPC plugin need it on the loader path while generating the stubs.
set(_qo_lib_path "")
foreach(_qo_dir "${_qo_grpc_prefix}/lib" "${_qo_protobuf_prefix}/lib")
  if(EXISTS "${_qo_dir}")
    list(APPEND _qo_lib_path "${_qo_dir}")
  endif()
endforeach()
list(APPEND _qo_lib_path "$ENV{LD_LIBRARY_PATH}")
list(JOIN _qo_lib_path ":" _qo_ld_library_path)

set(QOROUTER_PROTO_FILE "${CMAKE_CURRENT_SOURCE_DIR}/../proto/router.proto")
set(QOROUTER_GEN_DIR "${CMAKE_CURRENT_BINARY_DIR}/generated")
file(MAKE_DIRECTORY "${QOROUTER_GEN_DIR}")

add_custom_command(
  OUTPUT
    "${QOROUTER_GEN_DIR}/router.pb.cc"
    "${QOROUTER_GEN_DIR}/router.pb.h"
    "${QOROUTER_GEN_DIR}/router.grpc.pb.cc"
    "${QOROUTER_GEN_DIR}/router.grpc.pb.h"
  COMMAND ${CMAKE_COMMAND} -E env "LD_LIBRARY_PATH=${_qo_ld_library_path}"
          "${QOROUTER_PROTOC}"
          -I "${CMAKE_CURRENT_SOURCE_DIR}/../proto"
          --cpp_out "${QOROUTER_GEN_DIR}"
          --grpc_out "${QOROUTER_GEN_DIR}"
          --plugin=protoc-gen-grpc=$<TARGET_FILE:gRPC::grpc_cpp_plugin>
          "${QOROUTER_PROTO_FILE}"
  DEPENDS "${QOROUTER_PROTO_FILE}"
  COMMENT "Generating C++ protobuf/gRPC stubs from proto/router.proto"
  VERBATIM
)

add_executable(qorouter_client
  client.cpp
  "${QOROUTER_GEN_DIR}/router.pb.cc"
  "${QOROUTER_GEN_DIR}/router.grpc.pb.cc"
)
target_include_directories(qorouter_client PRIVATE "${QOROUTER_GEN_DIR}")
target_link_libraries(qorouter_client PRIVATE
  gRPC::grpc++
  protobuf::libprotobuf
)
# Keep the fetched shared objects resolvable when the binary runs from the
# build tree, without needing LD_LIBRARY_PATH.
set_target_properties(qorouter_client PROPERTIES
  BUILD_RPATH "${_qo_grpc_prefix}/lib;${_qo_protobuf_prefix}/lib"
)

message(STATUS "gRPC found, building client (grpc: ${_qo_grpc_prefix}, protoc: ${QOROUTER_PROTOC})")
