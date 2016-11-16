# Build libhttp_interface
lib_LTLIBRARIES = libhttp_interface.la

libhttp_interface_la_SOURCES := src/qmmf_http_interface.cpp
libhttp_interface_la_SOURCES += src/qmmf_camera_configuration.cpp

libhttp_interface_la_CPPFLAGS := -I$(top_srcdir)/httpinterface/inc
libhttp_interface_la_CPPFLAGS += -I$(top_srcdir)/rtspinterface/
libhttp_interface_la_CPPFLAGS += -I$(top_srcdir)/muxinterface/inc
libhttp_interface_la_CPPFLAGS += -I$(top_srcdir)/vaminterface/inc
libhttp_interface_la_CPPFLAGS += -I$(CAMERAHAL_CFLAGS)
libhttp_interface_la_CPPFLAGS += -std=c++11 -std=gnu++0x -std=c++0x -std=gnu++11 -Wall
libhttp_interface_la_LDFLAGS  := -lutils -lcamera_client -lcamera_metadata -lpthread -ldl -llog
libhttp_interface_la_LDFLAGS  += -lqmmf_recorder_client -lVAManager -ljson_apis -lav_queue
libhttp_interface_la_LIBADD   := $(top_builddir)/rtspinterface/liblive555rtsp_in.la
libhttp_interface_la_LIBADD   += $(top_builddir)/muxinterface/libmux_interface.la
libhttp_interface_la_LIBADD   += $(top_builddir)/vaminterface/libvam_interface.la

# gtest app
bin_PROGRAMS := http_interface_gtest

http_interface_gtest_SOURCES  := gtest/qmmf_http_interface_gtest.cpp
http_interface_gtest_CPPFLAGS := $(libhttp_interface_la_CPPFLAGS) -I$(top_srcdir)
http_interface_gtest_LDADD    := libhttp_interface.la -lgtest -lgtest_main
http_interface_gtest_LDFLAGS  := $(libhttp_interface_la_LDFLAGS)
