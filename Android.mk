######Build web server#############################################
LOCAL_PATH := $(call my-dir)
include $(LOCAL_PATH)/common.mk
LOCAL_BUILD_WEBSRV = $(shell pushd $(LOCAL_PATH) > /dev/null;. build.sh $(IS_ANDROID_O_OR_ABOVE); popd > /dev/null)
$(warning Web Server Build $(LOCAL_BUILD_WEBSRV))

include $(call all-subdir-makefiles)
