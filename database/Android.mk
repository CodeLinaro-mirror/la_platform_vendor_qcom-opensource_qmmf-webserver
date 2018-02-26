LOCAL_PATH := $(call my-dir)

QMMF_WEBSERVER_TOP_SRCDIR := $(LOCAL_PATH)/..

include $(QMMF_WEBSERVER_TOP_SRCDIR)/build.mk

ifneq (,$(BUILD_QMMMF))

# Build libdatabase

include $(CLEAR_VARS)

include $(QMMF_WEBSERVER_TOP_SRCDIR)/common.mk

LOCAL_C_INCLUDES += $(LOCAL_PATH)/inc
LOCAL_C_INCLUDES += $(TOP)/external/sqlite/dist

LOCAL_SRC_FILES = src/qmmf_database.cc

LOCAL_SHARED_LIBRARIES += libsqlite

LOCAL_MODULE = libqmmf_database

include $(BUILD_SHARED_LIBRARY)

endif # BUILD_QMMMF
