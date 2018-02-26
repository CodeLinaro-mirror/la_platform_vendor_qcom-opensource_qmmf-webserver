LOCAL_PATH := $(call my-dir)

QMMF_WEBSERVER_TOP_SRCDIR := $(LOCAL_PATH)/..

include $(QMMF_WEBSERVER_TOP_SRCDIR)/build.mk

ifneq (,$(BUILD_QMMMF))

# Build libjpeg_encoder

include $(CLEAR_VARS)

include $(QMMF_WEBSERVER_TOP_SRCDIR)/common.mk

LOCAL_C_INCLUDES += $(LOCAL_PATH)/inc

LOCAL_SRC_FILES = src/qmmf_jpeg_encoder.cc

LOCAL_EXPORT_C_INCLUDE_DIRS := $(LOCAL_PATH)/inc

LOCAL_SHARED_LIBRARIES += libjpeg

LOCAL_MODULE = libqmmf_jpeg_encoder

include $(BUILD_SHARED_LIBRARY)

endif # BUILD_QMMMF
