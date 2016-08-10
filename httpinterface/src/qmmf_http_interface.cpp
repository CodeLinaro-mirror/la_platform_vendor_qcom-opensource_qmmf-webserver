/*
* Copyright (c) 2016, The Linux Foundation. All rights reserved.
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

#include <qmmf-sdk/qmmf_recorder.h>
#include <qmmf-sdk/qmmf_recorder_params.h>
#include <qmmf_rtsp_server_interface.h>
#include <utils/Log.h>
#include <utils/Mutex.h>
#include <utils/KeyedVector.h>
#include <utils/Errors.h>
#include "qmmf_http_interface.h"

#define MIN(a, b) ((a) < (b) ? (a) : (b))

namespace qmmf {

namespace httpinterface {

using namespace recorder;
using namespace android;

typedef struct RTSPContext_t {
    RtspServerInterface *rtsp_server;
    que_t *rtsp_video_queue;
    que_t *rtsp_audio_queue;
    que_t *rtsp_meta_queue;
    VideoFormat format_type;
    bool is_mp2ts;
    uint16_t rtsp_port;
    char *rtsp_url;
} RTSPContext;

class HTTPInterface {
 public:

  //Module functionality
  static int32_t Open(struct qmmf_module_t *module);
  static int32_t Close(struct qmmf_module_t *module);

  //Interface functionality
  static int32_t ConnectOp(struct qmmf_module_t *module);
  static int32_t DisconnectOp(struct qmmf_module_t *module);
  static int32_t StartCameraOp(struct qmmf_module_t *module, uint32_t *cameras,
                               uint32_t num_cameras,
                               qmmf_camera_start_param start_parms);
  static int32_t StopCameraOp(struct qmmf_module_t *module, uint32_t *cameras,
                              uint32_t num_cameras);
  static int32_t CreateSessionOp(struct qmmf_module_t *module,
                                 uint32_t *session_id);
  static int32_t DeleteSessionOp(struct qmmf_module_t *module,
                                 uint32_t session_id);
  static int32_t CreateVideoTrackOp(struct qmmf_module_t *module,
                               qmmf_video_track_param track_parm);
  static int32_t DeleteVideoTrackOp(struct qmmf_module_t *module,
                               uint32_t session_id, uint32_t track_id);
  static int32_t StartSessionOp(struct qmmf_module_t *module,
                                uint32_t session_id);
  static int32_t StopSessionOp(struct qmmf_module_t *module,
                               uint32_t session_id, uint32_t flush);
  static int32_t CaptureImageOp(struct qmmf_module_t *module,
                                qmmf_image_param image_param);
  static qmmf_status * GetStatusOp(struct qmmf_module_t *module);

 private:

  HTTPInterface() {};

  int32_t Connect();
  int32_t Disconnect();
  int32_t StartCamera(uint32_t *cameras, uint32_t num_cameras,
                      qmmf_camera_start_param start_parms);
  int32_t StopCamera(uint32_t *cameras, uint32_t num_cameras);
  int32_t CreateSession(uint32_t *session_id);
  int32_t DeleteSession(uint32_t session_id);
  int32_t CreateVideoTrack(qmmf_video_track_param track_parms);
  int32_t DeleteVideoTrack(uint32_t session_id, uint32_t track_id);
  int32_t StartSession(uint32_t session_id);
  int32_t StopSession(uint32_t session_id, uint32_t flush);
  int32_t CaptureImage(qmmf_image_param image_param);
  qmmf_status * GetStatus();

  int32_t InitRTSPServerLocked(uint32_t track_id,
                               const VideoTrackCreateParam &param);
  int32_t CloseRTSPServerLocked(uint32_t track_id);
  void RecorderEventCb(EventType event_type, void *event_data,
                       size_t event_data_size);
  void SessionEventCb(EventType event_type, void *event_data,
                      size_t event_data_size);
  void VideoTrackCb(uint32_t track_id, std::vector<TrackBuffer> buffers,
                    void *meta_param, TrackMetaParamType meta_type,
                    size_t meta_size);
  void SnapshotCb(void *buffer, uint32_t buffer_size);

  /**Not allowed */
  HTTPInterface(const HTTPInterface &);
  HTTPInterface &operator=(const HTTPInterface &);

  Mutex lock_;
  KeyedVector<uint32_t, uint32_t> session_map_;
  Recorder recorder_;
  KeyedVector<uint32_t, RTSPContext> rtsp_servers_;
  KeyedVector<uint32_t, qmmf_video_track_status> video_tracks_;
};

extern "C" {
qmmf_http_interface QMMF_MODULE = {
    HTTPInterface::Open,
    HTTPInterface::Close,
};
}

int32_t HTTPInterface::Open(struct qmmf_module_t *module) {
  if (NULL == module) {
    ALOGE("%s: Bad module parameter!", __func__);
    return BAD_VALUE;
  }

  memset(module, 0, sizeof(struct qmmf_module_t));
  module->priv = new HTTPInterface();
  if (NULL == module->priv) {
    ALOGE("%s: No memory for module!", __func__);
    return NO_MEMORY;
  }

  module->connect = HTTPInterface::ConnectOp;
  module->disconnect = HTTPInterface::DisconnectOp;
  module->start_camera = HTTPInterface::StartCameraOp;
  module->stop_camera = HTTPInterface::StopCameraOp;
  module->create_session = HTTPInterface::CreateSessionOp;
  module->delete_session = HTTPInterface::DeleteSessionOp;
  module->create_video_track = HTTPInterface::CreateVideoTrackOp;
  module->delete_video_track = HTTPInterface::DeleteVideoTrackOp;
  module->start_session = HTTPInterface::StartSessionOp;
  module->stop_session = HTTPInterface::StopSessionOp;
  module->capture_image = HTTPInterface::CaptureImageOp;
  module->get_status = HTTPInterface::GetStatusOp;

  return NO_ERROR;
}

int32_t HTTPInterface::Close(struct qmmf_module_t *module) {
  if (NULL == module) {
    ALOGE("%s: Bad module parameter!", __func__);
    return BAD_VALUE;
  }

  if (NULL == module->priv) {
    ALOGE("%s: No valid module!", __func__);
    return BAD_VALUE;
  }

  HTTPInterface *httpIntf = (HTTPInterface *) module->priv;
  delete httpIntf;
  memset(module, 0, sizeof(struct qmmf_module_t));

  return NO_ERROR;
}

int32_t HTTPInterface::ConnectOp(struct qmmf_module_t *module) {
  if (NULL == module) {
    ALOGE("%s: Bad module parameter!", __func__);
    return BAD_VALUE;
  }

  if (NULL == module->priv) {
    ALOGE("%s: No valid module!", __func__);
    return BAD_VALUE;
  }

  HTTPInterface *httpIntf = (HTTPInterface *) module->priv;

  return httpIntf->Connect();
}

int32_t HTTPInterface::StartCameraOp(struct qmmf_module_t *module,
                                     uint32_t *cameras, uint32_t num_cameras,
                                     qmmf_camera_start_param start_parms) {
  if (NULL == module) {
    ALOGE("%s: Bad module parameter!", __func__);
    return BAD_VALUE;
  }

  if (NULL == module->priv) {
    ALOGE("%s: No valid module!", __func__);
    return BAD_VALUE;
  }

  HTTPInterface *httpIntf = (HTTPInterface *) module->priv;

  return httpIntf->StartCamera(cameras, num_cameras, start_parms);
}

int32_t HTTPInterface::CreateSessionOp(struct qmmf_module_t *module,
                                       uint32_t *session_id) {
  if (NULL == module) {
    ALOGE("%s: Bad module parameter!", __func__);
    return BAD_VALUE;
  }

  if (NULL == module->priv) {
    ALOGE("%s: No valid module!", __func__);
    return BAD_VALUE;
  }

  if (NULL == session_id) {
    ALOGE("%s: Invalid session Id!", __func__);
    return BAD_VALUE;
  }

  HTTPInterface *httpIntf = (HTTPInterface *) module->priv;

  return httpIntf->CreateSession(session_id);
}

int32_t HTTPInterface::DeleteSessionOp(struct qmmf_module_t *module,
                                       uint32_t session_id) {
  if (NULL == module) {
    ALOGE("%s: Bad module parameter!", __func__);
    return BAD_VALUE;
  }

  if (NULL == module->priv) {
    ALOGE("%s: No valid module!", __func__);
    return BAD_VALUE;
  }

  HTTPInterface *httpIntf = (HTTPInterface *) module->priv;

  return httpIntf->DeleteSession(session_id);
}

int32_t HTTPInterface::StopCameraOp(struct qmmf_module_t *module,
                                    uint32_t *cameras, uint32_t num_cameras) {
  if (NULL == module) {
    ALOGE("%s: Bad module parameter!", __func__);
    return BAD_VALUE;
  }

  if (NULL == module->priv) {
    ALOGE("%s: No valid module!", __func__);
    return BAD_VALUE;
  }

  HTTPInterface *httpIntf = (HTTPInterface *) module->priv;

  return httpIntf->StopCamera(cameras, num_cameras);
}

int32_t HTTPInterface::CreateVideoTrackOp(struct qmmf_module_t *module,
                                          qmmf_video_track_param track_parm) {
  if (NULL == module) {
    ALOGE("%s: Bad module parameter!", __func__);
    return BAD_VALUE;
  }

  if (NULL == module->priv) {
    ALOGE("%s: No valid module!", __func__);
    return BAD_VALUE;
  }

  HTTPInterface *httpIntf = (HTTPInterface *) module->priv;

  return httpIntf->CreateVideoTrack(track_parm);
}

int32_t HTTPInterface::DeleteVideoTrackOp(struct qmmf_module_t *module,
                                          uint32_t session_id, uint32_t track_id) {
  if (NULL == module) {
    ALOGE("%s: Bad module parameter!", __func__);
    return BAD_VALUE;
  }

  if (NULL == module->priv) {
    ALOGE("%s: No valid module!", __func__);
    return BAD_VALUE;
  }

  HTTPInterface *httpIntf = (HTTPInterface *) module->priv;

  return httpIntf->DeleteVideoTrack(session_id, track_id);
}

int32_t HTTPInterface::StartSessionOp(struct qmmf_module_t *module,
                                      uint32_t session_id) {
  if (NULL == module) {
    ALOGE("%s: Bad module parameter!", __func__);
    return BAD_VALUE;
  }

  if (NULL == module->priv) {
    ALOGE("%s: No valid module!", __func__);
    return BAD_VALUE;
  }

  HTTPInterface *httpIntf = (HTTPInterface *) module->priv;

  return httpIntf->StartSession(session_id);
}

int32_t HTTPInterface::StopSessionOp(struct qmmf_module_t *module,
                                     uint32_t session_id, uint32_t flush) {
  if (NULL == module) {
    ALOGE("%s: Bad module parameter!", __func__);
    return BAD_VALUE;
  }

  if (NULL == module->priv) {
    ALOGE("%s: No valid module!", __func__);
    return BAD_VALUE;
  }

  HTTPInterface *httpIntf = (HTTPInterface *) module->priv;

  return httpIntf->StopSession(session_id, flush);
}

int32_t HTTPInterface::CaptureImageOp(struct qmmf_module_t *module,
                                      qmmf_image_param image_param) {
  if (NULL == module) {
    ALOGE("%s: Bad module parameter!", __func__);
    return BAD_VALUE;
  }

  if (NULL == module->priv) {
    ALOGE("%s: No valid module!", __func__);
    return BAD_VALUE;
  }

  HTTPInterface *httpIntf = (HTTPInterface *) module->priv;

  return httpIntf->CaptureImage(image_param);
}

qmmf_status * HTTPInterface::GetStatusOp(struct qmmf_module_t *module) {
  if (NULL == module) {
    ALOGE("%s: Bad module parameter!", __func__);
    return NULL;
  }

  if (NULL == module->priv) {
    ALOGE("%s: No valid module!", __func__);
    return NULL;
  }

  HTTPInterface *httpIntf = (HTTPInterface *) module->priv;

  return httpIntf->GetStatus();
}

int32_t HTTPInterface::DisconnectOp(struct qmmf_module_t *module) {
  if (NULL == module) {
    ALOGE("%s: Bad module parameter!", __func__);
    return BAD_VALUE;
  }

  if (NULL == module->priv) {
    ALOGE("%s: No valid module!", __func__);
    return BAD_VALUE;
  }

  HTTPInterface *httpIntf = (HTTPInterface *) module->priv;

  return httpIntf->Disconnect();
}

int32_t HTTPInterface::Connect() {
  RecorderCb recorder_status_cb;
  recorder_status_cb.event_cb = [&] ( EventType event_type, void *event_data,
          size_t event_data_size) { RecorderEventCb(event_type,event_data,
                                                    event_data_size); };

  return recorder_.Connect(recorder_status_cb);
}

int32_t HTTPInterface::StartCamera(uint32_t *cameras, uint32_t num_cameras,
                                   qmmf_camera_start_param start_parms) {
  std::vector<uint32_t> camera_vector;
  CameraStartParam params;
  memset(&params, 0, sizeof(params));
  params.flags = start_parms.flags;
  params.frame_rate = start_parms.frame_rate;
  params.zsl_height = start_parms.zsl_height;
  params.zsl_width = start_parms.zsl_width;
  params.zsl_mode = start_parms.zsl_mode;
  params.zsl_queue_depth = start_parms.zsl_queue_depth;
  camera_vector.insert(camera_vector.begin(), cameras, cameras + num_cameras);

  return recorder_.StartCamera(camera_vector, params);
}

int32_t HTTPInterface::StopCamera(uint32_t *cameras, uint32_t num_cameras) {
  std::vector<uint32_t> camera_vector;
  camera_vector.insert(camera_vector.begin(), cameras, cameras + num_cameras);

  return recorder_.StopCamera(camera_vector);
}

int32_t HTTPInterface::CreateSession(uint32_t *session_id) {
  SessionCb cb;
  cb.event_cb = [&] (EventType event_type, void *event_data,
      size_t event_data_size) { SessionEventCb(event_type, event_data,
                                              event_data_size); };

  return recorder_.CreateSession(cb, session_id);
}

int32_t HTTPInterface::DeleteSession(uint32_t session_id) {
  return recorder_.DeleteSession(session_id);
}

int32_t HTTPInterface::CreateVideoTrack(qmmf_video_track_param track_parms) {
  VideoTrackCreateParam video_track_param;
  memset(&video_track_param, 0x0, sizeof video_track_param);

  video_track_param.num_cameras   = MIN(track_parms.num_cameras,
                                        MAX_IN_DEVICES);
  memcpy(video_track_param.camera_ids, track_parms.camera_ids,
         (sizeof(video_track_param.camera_ids[0]) *
         video_track_param.num_cameras));
  video_track_param.width         = track_parms.width;
  video_track_param.height        = track_parms.height;
  video_track_param.frame_rate    = track_parms.framerate;
  video_track_param.out_device    = 0x01;
  switch (track_parms.codec) {
    case CODEC_HEVC:
      video_track_param.format_type = VideoFormat::kHEVC;
      break;
    case CODEC_AVC:
      video_track_param.format_type = VideoFormat::kAVC;
      video_track_param.codec_param.avc.idr_interval = 1;
      video_track_param.codec_param.avc.bitrate      = 10000000;
      video_track_param.codec_param.avc.profile = AVCProfileType::kBaseline;
      video_track_param.codec_param.avc.level   = AVCLevelType::kLevel3;
      video_track_param.codec_param.avc.ratecontrol_type =
          VideoRateControlType::kConstant;
      video_track_param.codec_param.avc.qp_params.enable_init_qp = true;
      video_track_param.codec_param.avc.qp_params.init_qp.init_IQP = 56;
      video_track_param.codec_param.avc.qp_params.init_qp.init_PQP = 56;
      video_track_param.codec_param.avc.qp_params.init_qp.init_BQP = 56;
      video_track_param.codec_param.avc.qp_params.init_qp.init_QP_mode = 0x7;
      video_track_param.codec_param.avc.qp_params.enable_qp_range = true;
      video_track_param.codec_param.avc.qp_params.qp_range.min_QP = 26;
      video_track_param.codec_param.avc.qp_params.qp_range.max_QP = 56;
      video_track_param.codec_param.avc.qp_params.enable_qp_IBP_range = true;
      video_track_param.codec_param.avc.qp_params.qp_IBP_range.min_IQP = 26;
      video_track_param.codec_param.avc.qp_params.qp_IBP_range.max_IQP = 56;
      video_track_param.codec_param.avc.qp_params.qp_IBP_range.min_PQP = 26;
      video_track_param.codec_param.avc.qp_params.qp_IBP_range.max_PQP = 56;
      video_track_param.codec_param.avc.qp_params.qp_IBP_range.min_BQP = 26;
      video_track_param.codec_param.avc.qp_params.qp_IBP_range.max_BQP = 56;
      break;
    case CODEC_JPEG:
      video_track_param.format_type = VideoFormat::kJPEG;
      break;
    case CODEC_YUV:
      video_track_param.format_type = VideoFormat::kYUV;
      break;
    case CODEC_RDI:
      video_track_param.format_type = VideoFormat::kBayerRDI;
      break;
    case CODEC_RAWIDEAL:
      video_track_param.format_type = VideoFormat::kBayerIdeal;
      break;
    case CODEC_MAX:
    default:
      ALOGE("%s: Unsupported codec: %d", __func__, track_parms.codec);
      return BAD_VALUE;
  }

  TrackCb video_track_cb;
  video_track_cb.data_cb = [&] (uint32_t track_id, std::vector<TrackBuffer>
                                buffers, void *meta_param,
                                TrackMetaParamType meta_type, size_t meta_size)
                                {VideoTrackCb(track_id, buffers, meta_param,
                                              meta_type, meta_size);};

  video_track_cb.event_cb = [&] (uint32_t track_id, EventType event_type,
                                 void *event_data, size_t event_data_size)
                                 { /* TODO */ };

  auto ret = recorder_.CreateVideoTrack(track_parms.session_id,
                                        track_parms.track_id,
                                        video_track_param,
                                        video_track_cb);
  if (NO_ERROR != ret) {
    ALOGE("%s: Unable to create video track: %d", __func__,
               ret);
    return ret;
  }

  Mutex::Autolock l(lock_);
  auto stat = InitRTSPServerLocked(track_parms.track_id, video_track_param);
  if (INVALID_OPERATION == stat) {
    ALOGV("%s: RTSP link not supported!", __func__);
  } else if (NO_ERROR != stat) {
    ALOGE("%s: Unable to initialize RTSP server: %d", __func__,
          stat);
    return stat;
  }
  session_map_.add(track_parms.track_id, track_parms.session_id);

  RTSPContext rtsp_ctx = rtsp_servers_.valueFor(track_parms.track_id);
  qmmf_video_track_status status;
  memset(&status, 0, sizeof(status));
  status.width = track_parms.width;
  status.height = track_parms.height;
  status.framerate = track_parms.framerate;
  status.track_id = track_parms.track_id;
  status.session_id = track_parms.session_id;
  status.codec = track_parms.codec;
  status.rtsp_url = rtsp_ctx.rtsp_url;
  video_tracks_.add(track_parms.track_id, status);

  return ret;
}

int32_t HTTPInterface::DeleteVideoTrack(uint32_t session_id,
                                        uint32_t track_id) {
  Mutex::Autolock l(lock_);

  auto ret = recorder_.DeleteVideoTrack(session_id, track_id);
  if (NO_ERROR != ret) {
    ALOGE("%s: Unable to delete video track: %d\n", __func__, ret);
    return ret;
  }

  session_map_.removeItem(track_id);
  video_tracks_.removeItem(track_id);
  ret = CloseRTSPServerLocked(track_id);
  if (NO_ERROR != ret) {
    ALOGE("%s: Unable to close RTSP server: %d", __func__,
               ret);
    return ret;
  }

  return ret;
}

int32_t HTTPInterface::Disconnect() {
  return recorder_.Disconnect();
}

int32_t HTTPInterface::StartSession(uint32_t session_id) {
  return recorder_.StartSession(session_id);
}

int32_t HTTPInterface::StopSession(uint32_t session_id, uint32_t flush) {
  return recorder_.StopSession(session_id, flush);
}

int32_t HTTPInterface::CaptureImage(qmmf_image_param image_args) {
  std::vector<uint32_t> camera_ids;
  for (size_t i = 0; i < image_args.num_cameras; i++) {
    camera_ids.push_back(image_args.camera_ids[i]);
  }

  ImageParam image_param;
  memset(&image_param, 0x0, sizeof image_param);
  // Only 1 image at a time is supported for now.
  image_param.num_images = 1;
  image_param.main_image_param.width = image_args.width;
  image_param.main_image_param.height = image_args.height;
  image_param.main_image_param.image_format = ImageFormat::kJPEG;
  image_param.main_image_param.image_quality = image_args.quality;

  CaptureImageCb cb = [&] ( void *buffer, uint32_t buffer_size) {
      SnapshotCb(buffer, buffer_size); };

  return recorder_.CaptureImage(camera_ids, image_param, cb);
}

qmmf_status * HTTPInterface::GetStatus() {
  Mutex::Autolock l(lock_);
  qmmf_status *ret = NULL;

  ret = (qmmf_status *) malloc(sizeof(*ret));
  if (NULL == ret) {
    ALOGE("%s: Unable to allocate status structure!\n", __func__);
    return ret;
  }

  size_t track_count = video_tracks_.size();
  ret->tracks = (qmmf_video_track_status *) malloc(
      sizeof(qmmf_video_track_status)*track_count);
  if (NULL == ret->tracks) {
    ALOGE("%s: Unable to allocate track status!\n", __func__);
    free(ret);
    ret = NULL;
    return ret;
  }

  ret->num_tracks = track_count;
  for (size_t i = 0; i < track_count; i++) {
    qmmf_video_track_status status = video_tracks_.valueAt(i);
    ret->tracks[i] = status;
  }

  return ret;
}

int32_t HTTPInterface::InitRTSPServerLocked(uint32_t track_id,
                                            const VideoTrackCreateParam &param) {
  RTSPContext_t rtsp_ctx;
  memset(&rtsp_ctx, 0, sizeof(rtsp_ctx));

  rtsp_ctx.rtsp_port = DEFAULT_PORT + track_id;
  rtsp_ctx.rtsp_server = new RtspServerInterface(rtsp_ctx.rtsp_port);
  if (NULL == rtsp_ctx.rtsp_server) {
    ALOGE("%s: No memory for RTSP server!", __func__);
    return NO_MEMORY;
  }
  rtsp_ctx.rtsp_server->CreateSMS();

  switch (param.format_type) {
    case VideoFormat::kAVC:
      RtspServerInterface::QueueInit(&rtsp_ctx.rtsp_video_queue);
      rtsp_ctx.rtsp_server->AddVideoSMSSToSMS(VIDEO_FORMAT_H264,
                                              param.frame_rate,
                                              rtsp_ctx.rtsp_video_queue);
      break;
    case VideoFormat::kYUV:
      RtspServerInterface::QueueInit(&rtsp_ctx.rtsp_meta_queue);
      rtsp_ctx.rtsp_server->AddMetaSMSSToSMS(rtsp_ctx.rtsp_meta_queue,
                                             param.frame_rate);
      break;
    case VideoFormat::kHEVC:
    case VideoFormat::kJPEG:
    case VideoFormat::kBayerRDI:
    case VideoFormat::kBayerIdeal:
    default:
      ALOGE("%s: Unsupported codec: %d\n", __func__, param.codec_param);
      delete rtsp_ctx.rtsp_server;
      return INVALID_OPERATION;
  }

  rtsp_ctx.rtsp_server->StartTaskScheduler();
  size_t url_size = rtsp_ctx.rtsp_server->GetURLSize();
  if (url_size) {
      rtsp_ctx.rtsp_url = (char *) malloc(url_size);
      if (rtsp_ctx.rtsp_url) {
          rtsp_ctx.rtsp_server->GetURL(rtsp_ctx.rtsp_url, url_size);
      } else {
        ALOGE("%s: No resources for URL string!", __func__);
      }
  } else {
    ALOGE("%s: RTSP URL size is invalid!", __func__);
  }
  rtsp_ctx.format_type = param.format_type;
  rtsp_servers_.add(track_id, rtsp_ctx);

  return NO_ERROR;
}

int32_t HTTPInterface::CloseRTSPServerLocked(uint32_t track_id)
{
  ssize_t idx = rtsp_servers_.indexOfKey(track_id);
  if (0 <= idx) {
    RTSPContext rtsp_ctx = rtsp_servers_.valueAt(idx);
    rtsp_ctx.rtsp_server->StopTaskScheduler();
    rtsp_ctx.rtsp_server->ResetRtspServer();
    RtspServerInterface::QueueDInit(&rtsp_ctx.rtsp_meta_queue);
    RtspServerInterface::QueueDInit(&rtsp_ctx.rtsp_video_queue);
    free(rtsp_ctx.rtsp_url);
    delete rtsp_ctx.rtsp_server;
    rtsp_servers_.removeItemsAt(idx, 1);
  } else {
    ALOGE("%s: No RTSP server present for streamID: %d", __func__,
               track_id);
  }

    return NO_ERROR;
}

void HTTPInterface::VideoTrackCb(uint32_t track_id,
                                 std::vector<TrackBuffer> buffers,
                                 void *meta_param,
                                 TrackMetaParamType meta_type,
                                 size_t meta_size) {
  uint32_t session_id = 0;
  {
    Mutex::Autolock l(lock_);
    ssize_t idx = session_map_.indexOfKey(track_id);
    if (NAME_NOT_FOUND == idx) {
      ALOGE("%s: Track id: %d not found in session map!\n", __func__);
      return;
    }
    session_id = session_map_.valueAt(idx);

    if (!rtsp_servers_.isEmpty()) {
      idx = rtsp_servers_.indexOfKey(track_id);
      if (NAME_NOT_FOUND != idx) {
        RTSPContext rtsp_ctx = rtsp_servers_.valueAt(idx);

        for (auto& iter : buffers) {
          switch (rtsp_ctx.format_type) {
            case VideoFormat::kAVC:
              RtspServerInterface::QuePushData("AVC",
                                               (uint8_t *) iter.data,
                                               iter.size,
                                               iter.timestamp,
                                               rtsp_ctx.rtsp_video_queue);
             break;
            case VideoFormat::kYUV:
              RtspServerInterface::QuePushData("META",
                                               (uint8_t *) iter.data,
                                               iter.size,
                                               iter.timestamp,
                                               rtsp_ctx.rtsp_meta_queue);
              break;
            case VideoFormat::kHEVC:
            case VideoFormat::kJPEG:
            case VideoFormat::kBayerRDI:
            case VideoFormat::kBayerIdeal:
            default:
              ALOGE("%s: Unsupported codec: %d\n", __func__,
                    rtsp_ctx.format_type);
          }
        }
      } else {
        ALOGE("%s: Track id: %d not found in RTSP server map!\n",
              __func__);
      }
    } else {
      ALOGE("%s: No active RTSP streams!", __func__);
    }
  }

  auto ret = recorder_.ReturnTrackBuffer(session_id, track_id, buffers);
  if(ret != 0) {
    ALOGE("%s: ReturnTrackBuffer failed: %d!", __func__, ret);
  }
}

void HTTPInterface::SnapshotCb(void *buffer, uint32_t buffer_size) {
  String8 file_path;
  size_t written_len;
  static uint32_t snapshot_count = 0;
  file_path.appendFormat("/data/qmmf_snapshot_%u.jpg", snapshot_count);

  FILE *file = fopen(file_path.string(), "w+");
  if (!file) {
    ALOGE("%s: Unable to open file(%s)", __func__,
        file_path.string());
    goto FAIL;
  }

  written_len = fwrite(buffer, sizeof(uint8_t), buffer_size, file);
  if (buffer_size != written_len) {
    ALOGE("%s: Bad Write error (%d):(%s)\n", __func__, errno,
          strerror(errno));
    goto FAIL;
  }

  snapshot_count++;

FAIL:
  if (file != NULL) {
    fclose(file);
  }
}

void HTTPInterface::RecorderEventCb(EventType event_type, void *event_data,
                                    size_t event_data_size) {
  //TBD: Once support for this callback is present in QMMF
}

void HTTPInterface::SessionEventCb(EventType event_type, void *event_data,
                                   size_t event_data_size) {
  //TBD: Once support for this callback is present in QMMF
}

} //namespace httpinterface ends here
} //namespace qmmf ends here
