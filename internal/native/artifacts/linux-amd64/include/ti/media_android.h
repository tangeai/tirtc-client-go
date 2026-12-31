#ifndef TI_MEDIA_ANDROID_H_
#define TI_MEDIA_ANDROID_H_

#include <stddef.h>
#include <stdint.h>

#include "ti/media.h"

#ifdef __cplusplus
extern "C" {
#endif

/**
 * Raw Android video decoder descriptor collected from the host platform.
 * Tri-state capability fields use 1 (true/supported), 0 (false/unsupported), and -1 (unknown).
 */
typedef struct TiAndroidVideoDecoderDescriptor {
  const char* name;
  TiMediaCodec codec;
  int32_t is_hardware_accelerated;
  int32_t is_software_only;
  int32_t is_vendor;
  int32_t low_latency_support;
  int32_t secure_required;
  int32_t tunneled_required;
  int32_t is_alias;
} TiAndroidVideoDecoderDescriptor;

#define TI_ANDROID_VIDEO_DECODER_DESCRIPTOR_INITIALIZER \
  {NULL, TI_MEDIA_CODEC_NONE, -1, -1, -1, -1, -1, -1, -1}

#if defined(__ANDROID__)
struct ANativeWindow;

TI_API TiError TI_CALL ti_android_audio_input_use_default_device(TiAudioInput* input);
TI_API TiError TI_CALL ti_android_audio_output_use_default_device(TiAudioOutput* output);
/**
 * Stores a deep copy of host-enumerated Android hardware decoder candidates on the output.
 * Clearing or replacing the rendering target retains these descriptors; pass (NULL, 0) or destroy
 * the output to clear them.
 */
TI_API TiError TI_CALL ti_android_video_output_set_decoder_descriptors(
    TiVideoOutput* output, const TiAndroidVideoDecoderDescriptor* descriptors, size_t count);
TI_API TiError TI_CALL ti_android_video_output_set_native_window(
    TiVideoOutput* output, struct ANativeWindow* native_window);
TI_API TiError TI_CALL ti_android_video_output_clear_target(TiVideoOutput* output);
#endif

#ifdef __cplusplus
}
#endif

#endif  // TI_MEDIA_ANDROID_H_
