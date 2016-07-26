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
#include <malloc.h>
#include "qmmf_queue.h"
#include <utils/Timers.h>
#include <sys/time.h>
#include <string.h>
#include <errno.h>

/******************************************************************************
  API Function define
 ******************************************************************************/
int queue_init(que_t** p, QueueType queuetype, int queuesize, int delayCount) {
  if (*p != NULL) {
    return -1;
  }

  if ((queuetype >= UNKNOWN_TYPE)) {
    return -1;
  }

  if ((REALTIME == queuetype) && (delayCount > queuesize)) {
    return -1;
  }

  *p = (que_t*)malloc(sizeof(que_t));
  if ((*p) == NULL) {
    return -1;
  }

  (*p)->head_node = (node_t*)malloc(sizeof(node_t));
  if (((*p)->head_node) == NULL) {
    free((*p));
    (*p) = NULL;
    return -1;
  }

  (*p)->head_node->prev = (*p)->head_node;
  (*p)->head_node->next = (*p)->head_node;
  (*p)->head_node->data = 0;
  if ((REALTIME == queuetype)) {
    (*p)->max_size = queuesize;
    (*p)->delay = delayCount;
  } else {
    (*p)->max_size = 0;
    (*p)->delay = 0;
  }

  (*p)->overflow = false;
  (*p)->type = queuetype;
  (*p)->queue_size = 0;
  (*p)->pps = NULL;
  (*p)->ppsLength = 0;
  (*p)->ispps = false;
  pthread_mutex_init(&(*p)->mutex, 0);
  pthread_cond_init(&(*p)->condv, 0);
  return 1;
}

void queue_wake(que_t* p) {
  if (p == NULL) {
    return;
  }
  pthread_mutex_lock(&p->mutex);
  if (p->queue_size == 0) {
    p->queue_size = -1;
  }
  pthread_cond_broadcast(&p->condv);
  pthread_mutex_unlock(&p->mutex);
}

void queue_free(que_t** p, void (*func)(void*)) {
  if ((*p) == NULL) {
    return;
  }
  queue_abort((*p), func);
  pthread_mutex_destroy(&(*p)->mutex);
  pthread_cond_destroy(&(*p)->condv);
  if ((NULL != (*p)->head_node)) {
    free((*p)->head_node);
  }
  if ((NULL != (*p)->pps)) {
    free((*p)->pps);
  }
  free((*p));
  (*p) = NULL;
}

int queue_push_head(que_t* p, void* databuf) {
  node_t* node = NULL;
  node_t* head = NULL;
  void* result = NULL;
  if (p == NULL) {
    return -1;
  }

  node = (node_t*)malloc(sizeof(node_t));
  if (node == NULL) {
    return -1;
  }
  node->data = databuf;
  pthread_mutex_lock(&p->mutex);
  if ((REALTIME == p->type)) {
    if ((p->queue_size >= p->max_size)) {
      node_t* node1;
      p->overflow = true;
      p->queue_size--;
      head = p->head_node;
      node1 = head->prev;
      head->prev = node1->prev;
      node1->prev->next = head;
      result = node1->data;
      free(node1);
      free_AVPacket(result);
    }
  }

  p->queue_size++;
  head = p->head_node;
  node->next = head->next;
  head->next->prev = node;
  node->prev = head;
  head->next = node;
  pthread_cond_signal(&p->condv);
  pthread_mutex_unlock(&p->mutex);
  return 0;
}

int queue_size(que_t* p) {
  int size = 0;
  if (p == NULL) {
    return -1;
  }
  pthread_mutex_lock(&p->mutex);
  size = p->queue_size;
  pthread_mutex_unlock(&p->mutex);
  return size;
}

void* queue_pop_tail(que_t* p) {
  node_t* node = NULL;
  node_t* head = NULL;
  void* result = NULL;
  if (p == NULL) {
    return 0;
  }
  pthread_mutex_lock(&p->mutex);
  while (p->queue_size == 0) {
    struct timeval now;
    struct timespec timeout;
    gettimeofday(&now, NULL);
    memset(&timeout, 0, sizeof(timeout));
    now.tv_usec += POP_WAIT_DELAY;
    if (now.tv_usec / 1000000) {
      timeout.tv_sec = now.tv_sec + (now.tv_usec / 1000000);
      timeout.tv_nsec = us2ns(now.tv_usec % 1000000);
    } else {
      timeout.tv_sec = now.tv_sec;
      timeout.tv_nsec = us2ns(now.tv_usec);
    }
    int ret = pthread_cond_timedwait(&p->condv, &p->mutex, &timeout);
    if (ETIMEDOUT == ret) {
      pthread_mutex_unlock(&p->mutex);
      return result;
    }
  }

  if (p->queue_size > 0) {
    if ((true == p->overflow)) {
      while ((p->queue_size > p->delay)) {
        p->queue_size--;
        head = p->head_node;
        node = head->prev;
        head->prev = node->prev;
        node->prev->next = head;
        result = node->data;
        free(node);
        free_AVPacket(result);
      }
      p->overflow = false;
    }
    p->queue_size--;
    head = p->head_node;
    node = head->prev;
    head->prev = node->prev;
    node->prev->next = head;
    result = node->data;
    free(node);
  } else {
    result = NULL;
  }
  pthread_mutex_unlock(&p->mutex);
  return result;
}

void queue_abort(que_t* p, void (*func)(void*)) {
  node_t* node = NULL;
  void* data = NULL;
  if (p == NULL) {
    return;
  }
  pthread_mutex_lock(&p->mutex);
  while (p->queue_size > 0) {
    node = p->head_node->next;
    data = node->data;
    if (data && func) {
      func(data);
    }
    p->head_node->next = node->next;
    free(node);
    p->queue_size--;
  }
  p->head_node->next = p->head_node;
  p->head_node->prev = p->head_node;
  pthread_mutex_unlock(&p->mutex);
}

void free_AVPacket(void* databuf) {
  if (databuf != NULL) {
    if ((NULL != ((AVPacket*)databuf)->data)) {
      free(((AVPacket*)databuf)->data);
    }
    free(databuf);
  }
}
