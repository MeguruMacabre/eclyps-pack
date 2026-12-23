import { useEffect, useRef } from "react";
export type Capture = { Faces: string[]; Pitch: number; FOV: number };
export function Panorama({ capture }: { capture: Capture }) {
  const ref = useRef<HTMLCanvasElement>(null);
  useEffect(() => {
    const canvas = ref.current;
    if (!canvas) return;
    const gl = canvas.getContext("webgl", { alpha: false, antialias: false });
    if (!gl) return;
    const vs =
      "attribute vec2 p; varying vec2 uv; void main(){uv=p;gl_Position=vec4(p,0.,1.);}";
    const fs = `precision mediump float;
  varying vec2 uv;uniform float yaw;uniform float pitch;uniform float fov;uniform float aspect;
  uniform sampler2D face0;uniform sampler2D face1;uniform sampler2D face2;uniform sampler2D face3;uniform sampler2D face4;uniform sampler2D face5;
  void main(){float v=uv.y*fov;float x=uv.x*fov*aspect;float y=sin(pitch)+v*cos(pitch);float z=cos(pitch)-v*sin(pitch);
  float old=x;x=old*cos(yaw)+z*sin(yaw);z=z*cos(yaw)-old*sin(yaw);
  vec3 a=abs(vec3(x,y,z));vec2 t;
  if(a.z>=a.x&&a.z>=a.y){if(z>=0.){t=vec2(x/a.z,y/a.z);gl_FragColor=texture2D(face0,vec2((t.x+1.)*.5,(1.-t.y)*.5));}else{t=vec2(-x/a.z,y/a.z);gl_FragColor=texture2D(face2,vec2((t.x+1.)*.5,(1.-t.y)*.5));}}
  else if(a.x>=a.y){if(x>=0.){t=vec2(-z/a.x,y/a.x);gl_FragColor=texture2D(face1,vec2((t.x+1.)*.5,(1.-t.y)*.5));}else{t=vec2(z/a.x,y/a.x);gl_FragColor=texture2D(face3,vec2((t.x+1.)*.5,(1.-t.y)*.5));}}
  else if(y>=0.){t=vec2(x/a.y,-z/a.y);gl_FragColor=texture2D(face4,vec2((t.x+1.)*.5,(1.-t.y)*.5));}
  else{t=vec2(x/a.y,z/a.y);gl_FragColor=texture2D(face5,vec2((t.x+1.)*.5,(1.-t.y)*.5));}}`;
    function shader(type: number, source: string) {
      const sh = gl!.createShader(type)!;
      gl!.shaderSource(sh, source);
      gl!.compileShader(sh);
      if (!gl!.getShaderParameter(sh, gl!.COMPILE_STATUS))
        throw Error("shader");
      return sh;
    }
    let program: WebGLProgram, vert: WebGLShader, frag: WebGLShader;
    try {
      vert = shader(gl.VERTEX_SHADER, vs);
      frag = shader(gl.FRAGMENT_SHADER, fs);
      program = gl.createProgram()!;
      gl.attachShader(program, vert);
      gl.attachShader(program, frag);
      gl.linkProgram(program);
      if (!gl.getProgramParameter(program, gl.LINK_STATUS)) return;
    } catch {
      return;
    }
    gl.useProgram(program);
    const buffer = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, buffer);
    gl.bufferData(
      gl.ARRAY_BUFFER,
      new Float32Array([-1, -1, 1, -1, -1, 1, 1, 1]),
      gl.STATIC_DRAW,
    );
    const attr = gl.getAttribLocation(program, "p");
    gl.enableVertexAttribArray(attr);
    gl.vertexAttribPointer(attr, 2, gl.FLOAT, false, 0, 0);
    const textures: WebGLTexture[] = [];
    let loaded = 0;
    let alive = true;
    let frame = 0;
    const start = performance.now();
    capture.Faces.forEach((url, i) => {
      const tex = gl.createTexture()!;
      textures.push(tex);
      const img = new Image();
      img.onload = () => {
        if (!alive) return;
        gl.activeTexture(gl.TEXTURE0 + i);
        gl.bindTexture(gl.TEXTURE_2D, tex);
        gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR);
        gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR);
        gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
        gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
        gl.texImage2D(
          gl.TEXTURE_2D,
          0,
          gl.RGBA,
          gl.RGBA,
          gl.UNSIGNED_BYTE,
          img,
        );
        gl.uniform1i(gl.getUniformLocation(program, "face" + i), i);
        loaded++;
      };
      img.src = url;
    });
    const yaw = gl.getUniformLocation(program, "yaw"),
      pitch = gl.getUniformLocation(program, "pitch"),
      fov = gl.getUniformLocation(program, "fov"),
      aspect = gl.getUniformLocation(program, "aspect");
    const render = (now: number) => {
      if (!alive) return;
      if (loaded === 6) {
        const dpr = Math.min(devicePixelRatio, 1.5);
        const w = Math.max(1, Math.floor(canvas.clientWidth * dpr)),
          h = Math.max(1, Math.floor(canvas.clientHeight * dpr));
        if (canvas.width !== w || canvas.height !== h) {
          canvas.width = w;
          canvas.height = h;
          gl.viewport(0, 0, w, h);
        }
        gl.uniform1f(yaw, (now - start) * 0.00008);
        gl.uniform1f(pitch, (-capture.Pitch * Math.PI) / 180);
        gl.uniform1f(fov, Math.tan((capture.FOV * Math.PI) / 360));
        gl.uniform1f(aspect, w / h);
        gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
        canvas.style.opacity = "1";
      }
      frame = requestAnimationFrame(render);
    };
    frame = requestAnimationFrame(render);
    return () => {
      alive = false;
      cancelAnimationFrame(frame);
      textures.forEach((t) => gl.deleteTexture(t));
      gl.deleteBuffer(buffer);
      gl.deleteProgram(program);
      gl.deleteShader(vert);
      gl.deleteShader(frag);
    };
  }, [capture]);
  return (
    <canvas
      ref={ref}
      className="cover panorama"
      style={{ opacity: 0, transition: "opacity .35s" }}
      aria-label="Последняя игровая панорама"
    />
  );
}
