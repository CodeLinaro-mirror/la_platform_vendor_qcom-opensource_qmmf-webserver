/*
* Copyright (c) 2016, 2018, The Linux Foundation. All rights reserved.
*
* Redistribution and use in source and binary forms, with or without
* modification, are permitted provided that the following conditions are
* met:
*     * Redistributions of source code must retain the above copyright
*       notice, this list of conditions and the following disclaimer.
*     * Redistributions in binary form must reproduce the above
*       copyright notice, this list of conditions and the following
*       disclaimer in the documentation and/or other materials provided
*       with the distribution.
*     * Neither the name of The Linux Foundation nor the names of its
*       contributors may be used to endorse or promote products derived
*       from this software without specific prior written permission.
*
* THIS SOFTWARE IS PROVIDED "AS IS" AND ANY EXPRESS OR IMPLIED
* WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED WARRANTIES OF
* MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NON-INFRINGEMENT
* ARE DISCLAIMED.  IN NO EVENT SHALL THE COPYRIGHT OWNER OR CONTRIBUTORS
* BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR
* CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF
* SUBSTITUTE GOODS OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR
* BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY,
* WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING NEGLIGENCE
* OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN
* IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
*/
#ifndef QMMF_CAMERA_CONFIGURATION_H_
#define QMMF_CAMERA_CONFIGURATION_H_

#include <qmmf-sdk/qmmf_recorder.h>
#include <qmmf-sdk/qmmf_recorder_params.h>
#include <camera/CameraMetadata.h>

namespace qmmf {

namespace httpinterface {

using namespace android;

class CameraConfiguration {
public:

  CameraConfiguration(CameraMetadata &static_info);
  ~CameraConfiguration();

  int32_t SetNRMode(const char *mode, CameraMetadata &meta);
  int32_t SetHDRMode(const char *mode, CameraMetadata &meta);
  int32_t SetIRMode(const char *mode, CameraMetadata &meta);
  int32_t SetEISMode(const char *mode, CameraMetadata &meta);
  int32_t SetZoom(float zoom, CameraMetadata &meta);
  char *GetSupportedNRModes() {return nr_modes_supported_;}
  char *GetSupportedHDRModes() {return hdr_modes_supported_;}
  char *GetSupportedIRModes() {return ir_modes_supported_;}
  char *GetSupportedEISModes() {return eis_modes_supported_;}

private:
  void InitSupportedNRModes();
  void InitSupportedHDRModes();
  void InitSupportedIRModes();
  void InitSupportedEISModes();

  /**Not allowed */
  CameraConfiguration(const CameraConfiguration &);
  CameraConfiguration &operator=(const CameraConfiguration &);

  std::map<std::string, camera_metadata_enum_android_noise_reduction_mode_t>
    nr_parms_to_mode_;
  char * nr_modes_supported_;
  std::map<std::string, int32_t> hdr_parms_to_mode_;
  char * hdr_modes_supported_;
  std::map<std::string, int32_t> ir_parms_to_mode_;
  char * ir_modes_supported_;
  std::map<std::string, int32_t> eis_parms_to_mode_;
  char * eis_modes_supported_;
  CameraMetadata &static_info_;
  static const char kModeOff[];
  static const char kModeOn[];
  static const char kNRModeFast[];
  static const char kNRModeHighQuality[];
  static const char kNRModeMinimal[];
  static const char kNRModeZSL[];
};


} //namespace httpinterface ends here
} //namespace qmmf ends here

#ifdef QCAMERA3_TAG_LOCAL_COPY
namespace qcamera {
// With the new camera backend design coming in Android-O ,
// vendor tags names, querying mechanism and file location
// have changed. The following code is being added to unblock
// compilation, till the new tags and their querying mechanism
// are being implemented.
#define QCAMERA3_AVAILABLE_VIDEO_HDR_MODES  0x800f0001
#define QCAMERA3_VIDEO_HDR_MODE  0x800f0000
#define QCAMERA3_VIDEO_HDR_MODE_ON  0x1
#define QCAMERA3_VIDEO_HDR_MODE_OFF  0x0
#define QCAMERA3_IR_MODE  0x80100000
#define QCAMERA3_IR_AVAILABLE_MODES  0x80100001
#define QCAMERA3_IR_MODE_OFF  0x0
#define QCAMERA3_IR_MODE_ON  0x1
}; // namespace qcamera.
#endif  // QCAMERA3_TAG_LOCAL_COPY

#endif /* QMMF_CAMERA_CONFIGURATION_H_ */
