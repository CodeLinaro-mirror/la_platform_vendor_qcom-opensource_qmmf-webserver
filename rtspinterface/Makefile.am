# Build liblive555rtsp_in
lib_LTLIBRARIES = liblive555rtsp_in.la

liblive555rtsp_in_la_SOURCES := qmmf_adts_rtime_framed_source.cpp
liblive555rtsp_in_la_SOURCES += qmmf_amr_rtime_framed_source.cpp
liblive555rtsp_in_la_SOURCES += qmmf_audio_rtime_server_media_subsession.cpp
liblive555rtsp_in_la_SOURCES += qmmf_mp2ts_rtime_framed_source.cpp
liblive555rtsp_in_la_SOURCES += qmmf_mp2ts_rtime_server_media_subsession.cpp
liblive555rtsp_in_la_SOURCES += qmmf_mp2ts_es_rtime_server_media_subsession.cpp
liblive555rtsp_in_la_SOURCES += qmmf_metadata_server_media_subsession.cpp
liblive555rtsp_in_la_SOURCES += qmmf_metadata_framed_source.cpp
liblive555rtsp_in_la_SOURCES += qmmf_realtime_rtsp_server.cpp
liblive555rtsp_in_la_SOURCES += qmmf_video_rtime_framed_source.cpp
liblive555rtsp_in_la_SOURCES += qmmf_video_rtime_server_media_subsession.cpp
liblive555rtsp_in_la_SOURCES += qmmf_rtsp_server_interface.cpp
liblive555rtsp_in_la_SOURCES += qmmf_queue.cpp

liblive555rtsp_in_la_CPPFLAGS := -Wall -Wextra -Werror
liblive555rtsp_in_la_CPPFLAGS += -std=c++11 -std=gnu++0x -std=c++0x -std=gnu++11
liblive555rtsp_in_la_LDFLAGS := -llog -lcutils
liblive555rtsp_in_la_LDFLAGS += -lBasicUsageEnvironment
liblive555rtsp_in_la_LDFLAGS += -lgroupsock
liblive555rtsp_in_la_LDFLAGS += -lliveMedia
liblive555rtsp_in_la_LDFLAGS += -lUsageEnvironment