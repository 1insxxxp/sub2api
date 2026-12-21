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

// A soft density field moves through three wind layers. Light is integrated front to back.
export const skyFragmentShader = /* glsl */ `
precision highp sampler3D;
uniform sampler3D uNoise;
uniform float uTime;
uniform float uAspect;
uniform vec2 uPointer;
varying vec2 vUv;

float ellipsoid(vec3 p, vec3 center, vec3 radius) {
  return (length((p - center) / radius) - 1.0) * min(radius.x, min(radius.y, radius.z));
}
float mergeCloud(float a, float b) {
  float h = max(0.6 - abs(a - b), 0.0) / 0.6;
  return min(a, b) - h * h * 0.15;
}
float cloudShape(vec3 p) {
  float portrait = 1.0 - smoothstep(0.56, 1.15, uAspect);
  // Slow, bounded advection keeps a cloud bank in frame during long visits.
  float nearLayer = 1.0 - smoothstep(0.25, 1.3, p.y);
  float breeze = sin(uTime * 0.026) * mix(0.42, 0.96, nearLayer);
  p.x += breeze + sin(p.y * 1.7 + p.z * 0.8 + uTime * 0.055) * 0.11;
  p.y -= sin(p.x * 1.35 - p.z * 0.6 + uTime * 0.038) * 0.085;
  vec3 q = p - vec3(uAspect * 1.78, -1.82 - portrait * 0.55, 0.0);
  float d = ellipsoid(q, vec3(-1.0, -0.18, -0.15), vec3(1.65, 0.67, 1.0));
  d = mergeCloud(d, ellipsoid(q, vec3(-0.45, 0.45, 0.1), vec3(1.03, 0.98, 1.05)));
  d = mergeCloud(d, ellipsoid(q, vec3(0.44, 0.13, -0.1), vec3(1.42, 0.76, 0.95)));
  d = mergeCloud(d, ellipsoid(q, vec3(0.04, 1.03, 0.03), vec3(0.63, 0.66, 0.71)));
  d = mergeCloud(d, ellipsoid(q, vec3(1.45, -0.38, 0.08), vec3(1.2, 0.53, 0.82)));
  d = mergeCloud(d, ellipsoid(q, vec3(-1.96, -0.64, 0.05), vec3(1.0, 0.4, 0.74)));
  d = min(d, ellipsoid(p, vec3(-uAspect * 1.8, -2.45, -0.8), vec3(1.8, 0.67, 0.85)));
  return d;
}
float density(vec3 p, bool detailed) {
  float shape = cloudShape(p);
  if (shape > 0.4) return 0.0;
  vec3 wind = vec3(uTime * 0.013, -uTime * 0.0045, uTime * 0.003);
  vec3 q = p * 0.56 + wind;
  float base = texture(uNoise, q).r;
  float billow = texture(uNoise, q * 2.1 + vec3(0.32, -0.14, 0.23) + wind * 0.35).r;
  // Broad billows reshape the silhouette. Fine erosion only affects the outer shell.
  float field = -shape + (base - 0.49) * 1.72 + (billow - 0.5) * 0.68;
  if (detailed) {
    float edge = 1.0 - smoothstep(0.0, 0.45, -shape);
    float wisps = texture(uNoise, q * 5.2 + wind * 0.7).r;
    field -= (1.0 - wisps) * edge * 0.2;
  }
  return smoothstep(-0.07, 0.24, field);
}
float highClouds(vec2 screen) {
  // Upper wisps drift more slowly than the foreground bank and gently shear in the wind.
  float wind = uTime * 0.01;
  float drift = screen.x + wind + sin(screen.y * 1.1 + wind * 0.8) * 0.065;
  float curl = 0.075 * sin(drift * 1.15 + screen.y * 1.8 + wind * 0.7);
  vec3 q = vec3(drift * 0.16, screen.y * 0.84 - drift * 0.09 + curl, 0.43 + wind * 0.18);
  float streaks = texture(uNoise, q).r * 0.66 + texture(uNoise, q * 2.7).r * 0.34;
  float altitude = (screen.y - 1.26 - screen.x * 0.055) * 1.7;
  return smoothstep(0.38, 0.84, streaks) * exp(-altitude * altitude) * 0.74;
}
void main() {
  vec2 screen = (vUv * 2.0 - 1.0) * vec2(uAspect * 2.4, 2.4);
  vec3 sky = mix(vec3(0.74, 0.91, 1.0), vec3(0.064, 0.385, 0.88), pow(vUv.y, 0.78));
  sky = mix(sky, vec3(0.96, 0.985, 1.0), highClouds(screen + uPointer * 0.025) * 0.26);
  vec4 cloud = vec4(0.0);
  vec3 sun = normalize(vec3(-0.65, 1.0, 0.7));
  for (int i = 0; i < 28; i++) {
    float depth = 2.35 - float(i) * 0.175;
    vec3 p = vec3(screen * (1.0 - depth * 0.025) + uPointer * (0.06 + depth * 0.035), depth);
    float amount = density(p, true);
    if (amount > 0.001) {
      float shadow = density(p + sun * 0.42, false) * 0.58 + density(p + sun * 1.05, false) * 0.42;
      float transmission = exp(-shadow * 2.05);
      float ambient = smoothstep(-2.3, 0.9, p.y);
      vec3 shade = mix(vec3(0.4, 0.57, 0.75), vec3(0.64, 0.76, 0.87), ambient);
      // Soft skylight fills the shadows, while thin edges receive more transmitted sunlight.
      vec3 color = mix(shade, vec3(1.035, 1.02, 0.985), transmission * 0.88 + 0.12);
      color = mix(color, sky, mix(0.22, 0.035, smoothstep(-1.3, 0.7, depth)));
      float alpha = 1.0 - exp(-amount * 0.62);
      cloud.rgb += (1.0 - cloud.a) * color * alpha;
      cloud.a += (1.0 - cloud.a) * alpha;
      if (cloud.a > 0.985) break;
    }
  }
  gl_FragColor = vec4(cloud.rgb + sky * (1.0 - cloud.a), 1.0);
  #include <colorspace_fragment>
}
`
