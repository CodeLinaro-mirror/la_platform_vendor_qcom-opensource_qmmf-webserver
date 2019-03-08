LOCAL_CPP_EXTENSION := .cc

LOCAL_CFLAGS := -Wall -Wextra -Werror -std=c++14 -fexceptions

LOCAL_C_INCLUDES := $(QMMF_WEBSERVER_TOP_SRCDIR)/httpinterface/inc
LOCAL_C_INCLUDES += $(QMMF_WEBSERVER_TOP_SRCDIR)/rtspinterface
LOCAL_C_INCLUDES += $(QMMF_WEBSERVER_TOP_SRCDIR)/muxinterface/inc
LOCAL_C_INCLUDES += $(QMMF_WEBSERVER_TOP_SRCDIR)/vaminterface/inc
LOCAL_C_INCLUDES += $(TARGET_OUT_INTERMEDIATES)/KERNEL_OBJ/usr/include
LOCAL_C_INCLUDES += $(TOP)/system/core/libion/include
LOCAL_C_INCLUDES += $(TOP)/system/core/libion/kernel-headers

LOCAL_SHARED_LIBRARIES := libcutils libutils libdl liblog

LOCAL_32_BIT_ONLY := true

# ANDROID version check
ANDROID_MAJOR_VERSION :=$(shell echo $(PLATFORM_VERSION) | cut -f1 -d.)
IS_ANDROID_O_OR_ABOVE :=$(shell test $(ANDROID_MAJOR_VERSION) -gt 8 -o $(ANDROID_MAJOR_VERSION) -eq 8 && echo true)
ifeq ($(IS_ANDROID_O_OR_ABOVE),true)
LOCAL_CFLAGS += -DANDROID_O_OR_ABOVE
endif #ANDROID version check

# Enable libs/bins installation into vendor
ifeq ($(IS_ANDROID_O_OR_ABOVE),true)
LOCAL_VENDOR_MODULE := true
endif #LOCAL_VENDOR_MODULE

ifeq ($(TARGET_BOARD_PLATFORM),qcs605)
# Disable display service
DISABLE_DISPLAY := 1
LOCAL_CFLAGS += -DDISABLE_DISPLAY

#Disable Player Client
DISABLE_PLAYER_CLIENT := 1
LOCAL_CFLAGS += -DDISABLE_PLAYER_CLIENT

# Enable extra param
LOCAL_CFLAGS += -DEXTRA_PARAM_SUPPORT

# Enable MPEGH Encoder support
LOCAL_CFLAGS += -DMPEGH_ENCODER_SUPPORT

# Enable local QCamera3 tags support
LOCAL_CFLAGS += -DQCAMERA3_TAG_LOCAL_COPY
endif
