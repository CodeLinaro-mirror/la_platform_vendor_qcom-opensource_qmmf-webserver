######Build web server#############################################
LOCAL_PATH := $(call my-dir)
LOCAL_BUILD_WEBSRV = $(shell pushd $(LOCAL_PATH) > /dev/null;. build.sh; popd > /dev/null)
$(warning Web Server Build $(LOCAL_BUILD_WEBSRV))

include $(call all-subdir-makefiles)
