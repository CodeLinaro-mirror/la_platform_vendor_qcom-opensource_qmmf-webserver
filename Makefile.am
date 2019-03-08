BUILD_COMPONENTS =
BUILD_COMPONENTS += rtspinterface
BUILD_COMPONENTS += muxinterface
if !DISABLE_PP_JPEG
BUILD_COMPONENTS += jpegencoder
endif
BUILD_COMPONENTS += database
BUILD_COMPONENTS += vaminterface
BUILD_COMPONENTS += httpinterface
BUILD_COMPONENTS += networkinterface

SUBDIRS = $(BUILD_COMPONENTS)

pkgconfigdir = $(libdir)/pkgconfig
pkgconfig_DATA = qmmf-support.pc.in
EXTRA_DIST = $(pkgconfig_DATA)
