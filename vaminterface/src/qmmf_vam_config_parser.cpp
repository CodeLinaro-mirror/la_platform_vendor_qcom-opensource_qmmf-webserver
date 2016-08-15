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

#include <dlfcn.h>
#include <utils/Log.h>
#include "qmmf_vam_config_parser.h"

namespace qmmf {

namespace vaminterface {

const char VAMConfigParser::kLibPath[] = "/usr/lib/libjson_apis.so.0";
const char VAMConfigParser::kInit[] = "configuration_parser_init";
const char VAMConfigParser::kDeInit[] = "configuration_parser_deinit";
const char VAMConfigParser::kClear[] = "configuration_parser_clear";
const char VAMConfigParser::kParse[] = "configuration_parser_parse_doc";

VAMConfigParser::VAMConfigParser() :
      lib_handle_(NULL),
      parser_handle_(NULL),
      config_init_(NULL),
      config_deinit_(NULL),
      config_clear_(NULL),
      config_parse_(NULL) {}

VAMConfigParser::~VAMConfigParser() {
  if (NULL != lib_handle_) {
    if (NULL != config_deinit_) {
      config_deinit_(parser_handle_);
    }
    parser_handle_ = NULL;
    config_init_ = NULL;
    config_deinit_ = NULL;
    config_clear_ = NULL;
    config_parse_ = NULL;

    dlclose(lib_handle_);
    lib_handle_ = NULL;
  }
}

int32_t VAMConfigParser::Init() {
  int32_t ret;
  JSONVAStatus status;

  if (NULL != lib_handle_) {
    ALOGV("%s: Parser already initialized!\n", __func__);
    return NO_ERROR;
  }

  lib_handle_ = dlopen(kLibPath, RTLD_LAZY);
  if (NULL != lib_handle_) {
    config_init_ = (conf_parser_init) dlsym(lib_handle_, kInit);
    const char *dlsymError = dlerror();
    if (dlsymError) {
      ALOGE("%s: Unable to find parser init function: %s",
            __func__, dlsymError);
      ret = INVALID_OPERATION;
      goto exit;
    }

    config_deinit_ = (conf_parser_deinit) dlsym(lib_handle_, kDeInit);
    dlsymError = dlerror();
    if (dlsymError) {
      ALOGE("%s: Unable to find parser deinit function: %s",
            __func__, dlsymError);
      ret = INVALID_OPERATION;
      goto exit;
    }

    config_clear_ = (conf_parser_clear) dlsym(lib_handle_, kClear);
    dlsymError = dlerror();
    if (dlsymError) {
      ALOGE("%s: Unable to find parser clear function: %s",
            __func__, dlsymError);
      ret = INVALID_OPERATION;
      goto exit;
    }

    config_parse_ = (conf_parser_parse_doc) dlsym(lib_handle_, kParse);
    dlsymError = dlerror();
    if (dlsymError) {
      ALOGE("%s: Unable to find parser doc function: %s",
            __func__, dlsymError);
      ret = INVALID_OPERATION;
      goto exit;
    }

  } else {
    ALOGE("%s: Unable to open parser library: %s\n",
          __func__, dlerror());
    ret = UNKNOWN_ERROR;
    goto exit;
  }

  status = config_init_(&parser_handle_);
  if (JSON_VA_OK != status) {
    ALOGE("%s: Failed to initialize parser!\n", __func__);
    ret = UNKNOWN_ERROR;
    goto exit;
  }

  return ret;

exit:
  dlclose(lib_handle_);
  lib_handle_ = NULL;

  return ret;
}

int32_t VAMConfigParser::ConvertZones(JSONVAZone *json_zones,
                                      vaapi_zone *vam_zones, size_t count) {
    if((json_zones == NULL) || (vam_zones == NULL) ||
        (count == 0)) {
        return BAD_VALUE;
    }

    for(size_t i = 0; i < count; i++) {
        memset(vam_zones[i].id, '\0', sizeof(vam_zones[i].id));
        strncpy(vam_zones[i].id, vam_zones[i].id, sizeof(vam_zones[i].id) - 1);
        vam_zones[i].point_size = json_zones[i].cnt_points;
        vam_zones[i].points = new vaapi_point[json_zones[i].cnt_points];
        memset(vam_zones[i].points, 0,
               sizeof(vaapi_point)*json_zones[i].cnt_points);
        for(size_t j = 0; j < json_zones[i].cnt_points; j++) {
            vam_zones[i].points[j].x = json_zones[i].points[j].x;
            vam_zones[i].points[j].y = json_zones[i].points[j].y;
        }

        switch(json_zones[i].type) {
          case ZONE_TYPE_INCLUDE:
            vam_zones[i].zone_type = vaapi_include_zone;
            break;
          case ZONE_TYPE_EXCLUDE:
            vam_zones[i].zone_type = vaapi_exclude_zone;
            break;
          case LINE_TYPE_BOTH_DIR:
            vam_zones[i].zone_type = vaapi_line;
            break;
          case LINE_TYPE_IN:
            vam_zones[i].zone_type = vaapi_line_in;
            break;
          case LINE_TYPE_OUT:
            vam_zones[i].zone_type = vaapi_line_out;
            break;
          default:
            ALOGE("%s: Unsupported zone type %d\n",
                  __func__, json_zones[i].type);
            break;
        };
    }

    return NO_ERROR;
}

int32_t VAMConfigParser::ParseConfig(const char *json_config,
                                     struct vaapi_configuration &result) {
  int32_t ret;
  struct JSONConfiguration *config = NULL;
  vaapi_zone *zones = NULL;

  if (NULL == json_config) {
    return BAD_VALUE;
  }

  if ((NULL != config_clear_) && (NULL != config_parse_)) {
    JSONVAStatus status = config_clear_(&parser_handle_);
    if (JSON_VA_OK != status) {
      ALOGE("%s: Failed to clear parser!\n", __func__);
      ret = UNKNOWN_ERROR;
      goto exit;
    }

#if ENABLE_PARSE
    status = config_parse_(&parser_handle_, json_config, &config);
    if (JSON_VA_OK != status) {
      ALOGE("%s: Failed to parse configuration!\n", __func__);
      ret = UNKNOWN_ERROR;
      goto exit;
    }
#endif
  } else {
    ALOGE("%s: Parser not initialized!\n", __func__);
    ret = NO_INIT;
    goto exit;
  }

  if (NULL == config) {
    ALOGE("%s: Parsing failed, configuration invalid!\n", __func__);
    return UNKNOWN_ERROR;
  }

  if (0 < config->cnt_zones) {
    zones = new vaapi_zone[config->cnt_zones];
    if (NULL == zones) {
      ALOGE("%s: Unable to allocate zones!\n", __func__);
      ret = NO_MEMORY;
      goto exit;
    }

    memset(zones, 0, sizeof(vaapi_zone)*config->cnt_zones);
    ret = ConvertZones(config->zones, zones, config->cnt_zones);
    if (NO_ERROR != ret) {
      ALOGE("%s: Unable to convert zones!\n", __func__);
      goto exit;
    }
  }

  memset(result.version, '\0', sizeof(result.version));
  strncpy(result.version, config->version, sizeof(result.version) - 1);
  memset(result.id, '\0', sizeof(result.id));
  strncpy(result.id, config->id,
          sizeof(result.id) - 1);

  result.rule_size = config->cnt_atomic_rules;
  if (0 < result.rule_size) {
    result.rules = new vaapi_rule[result.rule_size];
    if (NULL == result.rules) {
      ALOGE("%s: Unable to allocate rules!\n", __func__);
      ret = NO_MEMORY;
      goto exit;
    }
    memset(result.rules, 0, sizeof(sizeof(vaapi_rule)*result.rule_size));

    size_t id_size = sizeof(result.rules[0].id);
    size_t name_size = sizeof(result.rules[0].name);
    for (size_t i = 0; i < result.rule_size; i++) {
      result.rules[i].minimum_size = config->atomic_rules[i].min_size;
      result.rules[i].sensitivity = config->atomic_rules[i].sensitivity;
      memset(result.rules[i].id, '\0', id_size);
      strncpy(result.rules[i].id, config->atomic_rules[i].id, id_size - 1);
      memset(result.rules[i].name, '\0', name_size);
      strncpy(result.rules[i].name, config->atomic_rules[i].name,
              name_size- 1);
      result.rules[i].type = static_cast<vaapi_event_type> (
          config->atomic_rules[i].event_type);
      result.rules[i].zone_size = config->atomic_rules[i].cnt_zones;
      if (0 < result.rules[i].zone_size) {
        result.rules[i].zones = new vaapi_zone[result.rules[i].zone_size];
        if (NULL == result.rules[i].zones) {
          ALOGE("%s: Unable to allocate zones!\n", __func__);
          ret = NO_MEMORY;
          goto exit;
        }

        memset(result.rules[i].zones, 0,
               sizeof(vaapi_zone) * result.rules[i].zone_size);
        for (size_t j = 0; j < result.rules[i].zone_size; j++) {
          for (size_t k = 0; k < config->cnt_zones; k++) {
            if (0 == strcmp(zones[k].id, config->atomic_rules[i].zone_ids[j])) {
              memcpy(&result.rules[i].zones[j], &zones[k], sizeof(vaapi_zone));
              if (0 < zones[k].point_size) {
                result.rules[i].zones[j].points = new
                    vaapi_point[zones[k].point_size];
                if (NULL == result.rules[i].zones[j].points) {
                  ALOGE("%s: Unable to allocate zone points!\n", __func__);
                  ret = NO_MEMORY;
                  goto exit;
                }
                memcpy(result.rules[i].zones[j].points, zones[k].points,
                       sizeof(vaapi_point) * zones[k].point_size);
              }
            }
          }
        }
      }
    }
  }

  FreeZones(zones, config->cnt_zones);

  return ret;

exit:

  FreeConfig(result);
  FreeZones(zones, config->cnt_zones);

  return ret;
}

void VAMConfigParser::FreeZones(struct vaapi_zone *zones, size_t zone_count) {
  if (NULL != zones) {
    for (size_t i = 0; i < zone_count; i++) {
      if (NULL != zones[i].points) {
        delete(zones[i].points);
      }
    }
    delete zones;
  }
}

void VAMConfigParser::FreeConfig(struct vaapi_configuration &config) {
  if (NULL != config.rules) {
    for (size_t i = 0; i < config.rule_size; i++) {
      FreeZones(config.rules[i].zones, config.rules[i].zone_size);
    }
    config.rules->zones = NULL;
    delete config.rules;
    config.rules = NULL;
  }
}

} //namespace vaminterface ends
} //namespace qmmf ends
