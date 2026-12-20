import { ImprovedNoise } from 'three/addons/math/ImprovedNoise.js'

/** A small, deterministic volume shared by every cloud in the scene. */
export function cloudNoise(size = 48): Uint8Array {
  const noise = new ImprovedNoise()
  const data = new Uint8Array(size ** 3)
  for (let z = 0; z < size; z++) {
    for (let y = 0; y < size; y++) {
      for (let x = 0; x < size; x++) {
        const px = x / size * 4
        const py = y / size * 4
        const pz = z / size * 4
        const value = noise.noise(px, py, pz) * 0.65 + noise.noise(px * 2, py * 2, pz * 2) * 0.25
          + noise.noise(px * 4, py * 4, pz * 4) * 0.1
        data[x + size * (y + size * z)] = Math.round(Math.max(0, Math.min(1, value * 0.5 + 0.5)) * 255)
      }
    }
  }
  return data
}

export function skyResolution(width: number, height: number, deviceRatio: number) {
  const ratio = Math.min(Math.max(deviceRatio, 1), width < 760 ? 1 : 1.25)
  const scale = Math.min(ratio, Math.sqrt((width < 760 ? 340_000 : 680_000) / Math.max(width * height, 1)))
  return { width: Math.max(1, Math.floor(width * scale)), height: Math.max(1, Math.floor(height * scale)) }
}

export const skyVertexShader = /* glsl */ `
varying vec2 vUv;
void main() {
  vUv = uv;
  gl_Position = vec4(position.xy, 0.0, 1.0);
}
`

// Clouds are a density volume. Wind changes their shape without stretching a photograph.
export const skyFragmentShader = /* glsl */ `
precision highp sampler3D;
uniform sampler3D uNoise;
uniform float uTime;
uniform float uAspect;
uniform vec2 uPointer;
varying vec2 vUv;

float puff(vec3 p, vec3 center, vec3 radius) {
  return (length((p - center) / radius) - 1.0) * min(radius.x, min(radius.y, radius.z));
}
float joinCloud(float a, float b) {
  float h = max(0.5 - abs(a - b), 0.0) * 2.0;
  return min(a, b) - h * h * 0.125;
}
float density(vec3 p) {
  p.x -= sin(uTime * 0.022) * 0.35 + sin(uTime * 0.013 + p.z * 0.5) * 0.1;
  p.y += sin(uTime * 0.018 + p.x * 0.3) * 0.035;
  vec3 q = p - vec3(uAspect * 1.55 + sin(uTime * 0.025) * 0.16, -1.0, 0.0);
  float d = puff(q, vec3(-1.0, -0.15, 0.0), vec3(1.4, 0.65, 0.9));
  d = joinCloud(d, puff(q, vec3(-0.25, 0.45, -0.1), vec3(0.9, 1.0, 1.0)));
  d = joinCloud(d, puff(q, vec3(-0.55, 1.05, 0.2), vec3(0.45, 0.55, 0.6)));
  d = joinCloud(d, puff(q, vec3(0.15, 0.9, 0.4), vec3(0.55, 0.45, 0.6)));
  d = joinCloud(d, puff(q, vec3(0.7, 0.15, 0.15), vec3(1.1, 0.8, 0.95)));
  d = joinCloud(d, puff(q, vec3(0.6, 0.85, 0.55), vec3(0.45, 0.45, 0.55)));
  d = joinCloud(d, puff(q, vec3(-1.1, 0.5, 0.55), vec3(0.55, 0.5, 0.65)));
  d = joinCloud(d, puff(q, vec3(-1.6, 0.15, 0.5), vec3(0.5, 0.4, 0.55)));
  d = joinCloud(d, puff(q, vec3(1.5, -0.35, -0.2), vec3(1.4, 0.65, 0.85)));
  d = joinCloud(d, puff(q, vec3(-1.9, -0.7, -0.15), vec3(1.1, 0.4, 0.7)));
  d = min(d, puff(p, vec3(-uAspect * 1.9, -2.35, -0.5), vec3(1.9, 0.7, 0.9)));
  d = min(d, puff(p, vec3(uAspect * 0.22, 1.25, -0.8), vec3(1.2, 0.23, 0.6)));
  d = min(d, puff(p, vec3(uAspect * 1.65, 1.8, -0.7), vec3(0.9, 0.25, 0.6)));
  if (d > 0.25) return 0.0;
  vec3 wind = vec3(uTime * 0.014, uTime * 0.003, 0.0);
  float detail = texture(uNoise, p * 0.42 - wind).r * 0.7
    + texture(uNoise, p * 1.4 - wind * 1.4).r * 0.23
    + texture(uNoise, p * 4.0 - wind * 1.8).r * 0.07;
  return smoothstep(0.02, 0.25, -d + (detail - 0.51) * 1.35);
}
void main() {
  vec2 screen = (vUv * 2.0 - 1.0 + uPointer * 0.025) * vec2(uAspect * 2.4, 2.4);
  vec3 sky = mix(vec3(0.61, 0.81, 0.94), vec3(0.15, 0.43, 0.75), pow(vUv.y, 0.7));
  vec4 cloud = vec4(0.0);
  vec3 sun = normalize(vec3(-0.8, 0.9, 0.25));
  for (int i = 0; i < 32; i++) {
    float depth = 2.75 - float(i) * 0.17;
    vec3 p = vec3(screen * (1.0 - depth * 0.025) + uPointer * depth * 0.04, depth);
    float amount = density(p);
    if (amount > 0.001) {
      float shadow = density(p + sun * 0.25) * 0.4 + density(p + sun * 0.65) * 0.75
        + density(p + sun * 1.3) * 0.8;
      float light = exp(-shadow * 1.4);
      vec3 color = mix(vec3(0.46, 0.62, 0.8), vec3(1.0, 0.995, 0.98), light);
      color = mix(color, sky, 0.08);
      float alpha = 1.0 - exp(-amount * 0.65);
      cloud.rgb += (1.0 - cloud.a) * color * alpha;
      cloud.a += (1.0 - cloud.a) * alpha;
      if (cloud.a > 0.98) break;
    }
  }
  gl_FragColor = vec4(cloud.rgb + sky * (1.0 - cloud.a), 1.0);
  #include <colorspace_fragment>
}
`
