LOCAL_PATH := $(call my-dir)

QMMF_WEBSERVER_TOP_SRCDIR := $(LOCAL_PATH)/..

include $(QMMF_WEBSERVER_TOP_SRCDIR)/build.mk

ifneq (,$(BUILD_QMMMF))

# Build libvam_interface

include $(CLEAR_VARS)

include $(QMMF_WEBSERVER_TOP_SRCDIR)/common.mk

LOCAL_C_INCLUDES += $(TOP)/system/media/camera/include
LOCAL_C_INCLUDES += $(QMMF_WEBSERVER_TOP_SRCDIR)/database/inc
LOCAL_C_INCLUDES += $(TOP)/external/sqlite/dist
LOCAL_C_INCLUDES += $(TARGET_OUT_HEADERS)/VAM

LOCAL_SRC_FILES = src/qmmf_vam_interface.cc
LOCAL_SRC_FILES += src/qmmf_vam_config_parser.cc

LOCAL_SHARED_LIBRARIES += libqmmf_recorder_client
LOCAL_SHARED_LIBRARIES += libqmmf_av_queue
LOCAL_SHARED_LIBRARIES += libqmmf_jpeg_encoder
LOCAL_SHARED_LIBRARIES += libqmmf_database

LOCAL_MODULE = libqmmf_vam_interface

include $(BUILD_SHARED_LIBRARY)

endif # BUILD_QMMMF
