AC_PREREQ(2.61)
AC_INIT([qmmf-support], 1.0.0)
AM_INIT_AUTOMAKE([foreign subdir-objects])
AC_CONFIG_SRCDIR([Makefile.am])
AC_CONFIG_HEADERS([config.h])
AC_CONFIG_MACRO_DIR([m4])

# Check for programs
LT_INIT
AC_PROG_LIBTOOL
AC_PROG_CXX
AC_PROG_CC
AM_PROG_CC_C_O
AC_PROG_AWK
AC_PROG_CPP
AC_PROG_INSTALL
AC_PROG_LN_S
AC_PROG_MAKE_SET
PKG_PROG_PKG_CONFIG

AS_CASE([$host],
        [arm*], [ARM=yes],
        [ARM=no]
)

ARM=yes

[CPPFLAGS="$CPPFLAGS -std=c++14 -Wall -Wextra -Werror"]

AC_SUBST([CFLAGS])
AC_SUBST([CPPFLAGS])
AC_SUBST([LIBS])

AC_ARG_WITH(sanitized-headers,
      AS_HELP_STRING([--with-sanitized-headers=DIR],
         [Specify the location of the sanitized Linux headers]),
      [CPPFLAGS="$CPPFLAGS -idirafter $withval"])

AC_ARG_WITH([camcommon],
      AC_HELP_STRING([with-camcommon=@<:@dir@:>@],
         [Specify the location of Camera stack common headers]),
      [camcommon_incdir=$withval])

AC_ARG_WITH([camifaceinc],
      AC_HELP_STRING([with-camifaceinc=@<:@dir@:>@],
         [Specify the location of Camera interface headers]),
      [camiface_incdir=$withval])

AC_ARG_WITH([exif],
      AC_HELP_STRING([with-exif=@<:@dir@:>@],
         [Specify the location of exif headers]),
      [exif_incdir=$withval])

AC_ARG_WITH([omxcore],
      AC_HELP_STRING([with-omxcore=@<:@dir@:>@],
         [Specify the location of OMX core headers]),
      [omxcore_incdir=$withval])

AC_ARG_WITH([openmax],
      AC_HELP_STRING([with-openmax=@<:@dir@:>@],
         [Specify the location of OpenMAX headers]),
      [openmax_incdir=$withval])

AC_ARG_WITH([sqlite],
      AC_HELP_STRING([with-sqlite=@<:@dir@:>@],
         [Specify the location of SQLite headers]),
      [sqlite_incdir=$withval])

AC_ARG_WITH([camerahal],
      AC_HELP_STRING([with-camerahal=@<:@dir@:>@],
         [Specify the location of CameraHal]),
      [camerahal_libdir=$withval],
      with_camerahal=no)

AC_ARG_WITH([ion],
      AC_HELP_STRING([--with-ion],
         [enable ion package, specify ion headers location]),
      [CPPFLAGS="$CPPFLAGS -I$withval"])

AC_ARG_ENABLE([enable-display],
       AC_HELP_STRING([--enable-display],
               [Enable display compilation [default=yes]]),
       [enable_display="${enableval}"])

AC_SUBST([CAMERASTACKCOMMON_CFLAGS], "${camcommon_incdir}")
AC_SUBST([CAMERAINTERFACE_CFLAGS], "${camiface_incdir}")
AC_SUBST([EXIF_CFLAGS], "${exif_incdir}")
AC_SUBST([OMXCORE_CFLAGS], "${omxcore_incdir}")
AC_SUBST([OPENMAX_CFLAGS], "${openmax_incdir}")

AC_SUBST([SQLITE_CFLAGS], "${sqlite_incdir}")

if test "x$with_camerahal" != "xno"; then
   AC_SUBST([CAMERAHAL_CFLAGS], "${camerahal_libdir}")
fi

PKG_CHECK_MODULES([DATA], [data])
AC_SUBST([DATA_CFLAGS])

PKG_CHECK_MODULES([DSUTILS], [dsutils])
AC_SUBST([DSUTILS_CFLAGS])

PKG_CHECK_MODULES([QMI], [qmi])
AC_SUBST([QMI_CFLAGS])

PKG_CHECK_MODULES([QMIF], [qmi-framework])
AC_SUBST([QMIF_CFLAGS])

AC_ARG_WITH([basemachine],
        AC_HELP_STRING([with-basemachine=@<:@machine name@:>@],
        [Specify the Machine name]),
        [case "${withval}" in
                qcs605) rd_target=true ;;
                sdmsteppe) sdmsteppe_target=true ;;
                apq8053) jacala_target=true ;;
                *) rd_target=false && sdmsteppe_target=false && jacala_target=false;
        esac],
        [rd_target=false && sdmsteppe_target=false && jacala_target=false])


AM_CONDITIONAL([DISABLE_PP_JPEG], [test x$rd_target = xtrue])
AM_CONDITIONAL([DISABLE_PLAYER_CLIENT], [test "x$sdmsteppe_target" = "xtrue" -o  "x$rd_target" = "xtrue" -o "x$jacala_target" = "xtrue"])
AM_CONDITIONAL([DISABLE_DISPLAY], [test "x$enable_display" = "xno"])

if test "x$enable_display" == "xno"; then
[CPPFLAGS="$CPPFLAGS -DDISABLE_DISPLAY"]
fi

if test "x$rd_target" == "xtrue" || test "x$sdmsteppe_target" == "xtrue"; then
[CPPFLAGS="$CPPFLAGS -DDISABLE_PP_JPEG"]
[CPPFLAGS="$CPPFLAGS -DDISABLE_PLAYER_CLIENT"]
[CPPFLAGS="$CPPFLAGS -DQCAMERA3_TAG_LOCAL_COPY"]
fi

AC_CONFIG_FILES([ \
    Makefile \
    rtspinterface/Makefile \
    muxinterface/Makefile \
    jpegencoder/Makefile \
    database/Makefile \
    vaminterface/Makefile \
    httpinterface/Makefile \
    networkinterface/Makefile \
])
AC_OUTPUT
