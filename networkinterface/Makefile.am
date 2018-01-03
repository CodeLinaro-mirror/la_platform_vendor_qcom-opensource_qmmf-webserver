# Build libnetwork_interface
lib_LTLIBRARIES = libnetwork_interface.la
libnetwork_interface_la_SOURCES = qmmf_network_interface.cc
libnetwork_interface_la_CPPFLAGS = $(DATA_CFLAGS) \
     $(DSUTILS_CFLAGS) \
     $(QMI_CFLAGS) \
     $(QMIF_CFLAGS)

requiredlibs = -lpthread -llog
libnetwork_interface_la_LIBADD = -lqcmap_client $(requiredlibs)

library_includedir = $(pkgincludedir)
library_include_HEADERS = ./qmmf_network_interface.h
