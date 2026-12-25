// 竖向固结度 UzOf 回归测试：从 index.html 抽取真实实现，与精确级数解逐点比对。
// 用法：node uzof_test.js（由 uzof_test.go 在 go test 中调用）
'use strict';
const fs = require('fs');
const path = require('path');

const html = fs.readFileSync(path.join(__dirname, 'index.html'), 'utf8');
const m = html.match(/function UzOf\(t,p\)\{[\s\S]*?\n\}/);
if (!m) {
  console.error('FAIL: 未在 index.html 中找到 UzOf 实现');
  process.exit(1);
}
const PI = Math.PI;
// eslint-disable-next-line no-eval
const UzOf = eval('(' + m[0] + ')');

// 精确解：级数前 400 项
function ref(Tv) {
  if (!(Tv > 0)) return 0;
  let s = 0;
  for (let k = 1; k < 800; k += 2) {
    s += Math.exp(-k * k * PI * PI * Tv / 4) / (k * k);
  }
  return 1 - 8 / PI / PI * s;
}
// 首项近似（规范式 4.7.1-2 原式）
function firstTerm(Tv) {
  return 1 - 8 / PI / PI * Math.exp(-PI * PI * Tv / 4);
}

function at(Tv) {
  const H = 1400; // cm
  const Cv = 5.73e-4; // cm²/s
  const t = Tv * H * H / Cv;
  return UzOf(t, { Cv: Cv, H: H });
}

const fail = [];
// 1) t = 0 必须为 0（首项式的 18.9% 假底值不得复现）
if (Math.abs(UzOf(0, { Cv: 5.73e-4, H: 1400 })) > 1e-12) {
  fail.push('t=0 时 Uz 不为 0：' + UzOf(0, { Cv: 5.73e-4, H: 1400 }));
}
// 2) 与精确级数逐点比对（<0.1 个百分点）
const pts = [0.0005, 0.001, 0.003, 0.01, 0.02, 0.05, 0.1, 0.2, 0.5, 1.0];
for (const Tv of pts) {
  const a = at(Tv), b = ref(Tv);
  // Tv<0.2 走小时间解/级数，要求 <0.1pp；Tv≥0.2 按规范首项式（Tv=0.2 处固有误差约 0.11pp）
  const tol = Tv < 0.2 ? 0.001 : 0.002;
  if (Math.abs(a - b) > tol) {
    fail.push(`Tv=${Tv}: UzOf=${(a * 100).toFixed(2)}% 精确=${(b * 100).toFixed(2)}% 差>${(tol * 100).toFixed(2)}pp`);
  }
}
// 3) 大 Tv 段与首项式一致（不改变已发布口径）
for (const Tv of [0.2, 0.3, 0.6, 1.0]) {
  if (Math.abs(at(Tv) - firstTerm(Tv)) > 1e-12) {
    fail.push(`Tv=${Tv}: 大 Tv 段未使用首项式`);
  }
}
// 4) 单调递增
let prev = -1;
for (let Tv = 0.001; Tv <= 1; Tv += 0.001) {
  const u = at(Tv);
  if (u < prev - 1e-12) { fail.push('Tv=' + Tv + ' 处非单调'); break; }
  prev = u;
}

if (fail.length) {
  console.error('FAIL\n  ' + fail.join('\n  '));
  process.exit(1);
}
console.log('ok  UzOf: t=0→0；Tv<0.2 十点与级数差<0.1pp，Tv≥0.2 按首项式（对级数容差 0.2pp，Tv=0.2 处固有误差约 0.11pp）；大 Tv 段与首项式完全一致；全程单调');
