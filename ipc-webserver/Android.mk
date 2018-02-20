LOCAL_PATH := $(call my-dir)

# Export config files for ipc-webserver
include $(CLEAR_VARS)
LOCAL_MODULE       := 360_cam.conf
LOCAL_MODULE_TAGS  := optional
LOCAL_MODULE_CLASS := ETC
LOCAL_SRC_FILES    := $(LOCAL_MODULE)
LOCAL_MODULE_PATH  := $(TARGET_OUT_VENDOR_ETC)/qmmf/ipc_webserver
include $(BUILD_PREBUILT)

include $(CLEAR_VARS)
LOCAL_MODULE       := audio_config
LOCAL_MODULE_TAGS  := optional
LOCAL_MODULE_CLASS := ETC
LOCAL_SRC_FILES    := $(LOCAL_MODULE)
LOCAL_MODULE_PATH  := $(TARGET_OUT_VENDOR_ETC)/qmmf/ipc_webserver
include $(BUILD_PREBUILT)

include $(CLEAR_VARS)
LOCAL_MODULE       := ip_cam.conf
LOCAL_MODULE_TAGS  := optional
LOCAL_MODULE_CLASS := ETC
LOCAL_SRC_FILES    := $(LOCAL_MODULE)
LOCAL_MODULE_PATH  := $(TARGET_OUT_VENDOR_ETC)/qmmf/ipc_webserver
include $(BUILD_PREBUILT)

include $(CLEAR_VARS)
LOCAL_MODULE       := net_config
LOCAL_MODULE_TAGS  := optional
LOCAL_MODULE_CLASS := ETC
LOCAL_SRC_FILES    := $(LOCAL_MODULE)
LOCAL_MODULE_PATH  := $(TARGET_OUT_VENDOR_ETC)/qmmf/ipc_webserver
include $(BUILD_PREBUILT)

include $(CLEAR_VARS)
LOCAL_MODULE       := res_config
LOCAL_MODULE_TAGS  := optional
LOCAL_MODULE_CLASS := ETC
LOCAL_SRC_FILES    := $(LOCAL_MODULE)
LOCAL_MODULE_PATH  := $(TARGET_OUT_VENDOR_ETC)/qmmf/ipc_webserver
include $(BUILD_PREBUILT)
