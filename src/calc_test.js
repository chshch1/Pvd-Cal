// 计算内核回归：从 index.html 抽取纯计算区块（常量 + UzOf/UOf/solveDe/consolOf 等）
// 用法：node calc_test.js（由 calc_test.go 在 go test 中调用）
'use strict';
const fs = require('fs');
const path = require('path');

const html = fs.readFileSync(path.join(__dirname, 'index.html'), 'utf8');
const start = html.indexOf('const PI = Math.PI;');
if (start < 0) { console.error('FAIL: 找不到计算区块起点'); process.exit(1); }
const endMark = 'function consolOf(kcm,e0,av){';
const tail = 'return CV_K*kcm*(1+e0)/av;';
const ti = html.indexOf(tail, html.indexOf(endMark));
const end = html.indexOf('}', ti) + 1;
if (html.indexOf(endMark) < 0 || ti < 0) { console.error('FAIL: 找不到计算区块终点'); process.exit(1); }
const src = html.slice(start, end);
// 区块里 $ / v 引用 document，只是定义不会执行，能在 node 下加载
const api = new Function(src + '\nreturn {PI,A1,deOf,dwOf,FnOf,FsOf,FrOf,Fof,UzOf,UrOf,UOf,solveDe,deSimplified,timeForTarget,buildParams,consolOf};')();

const fail = [];
const near = (a, b, tol) => Math.abs(a - b) <= tol || (!isFinite(a) && !isFinite(b));

// 算例参数（与 DEMO 一致）
function demoP(over) {
  const i = Object.assign({
    b: 10, delta: 0.4, qw: 25, L: 2000, kh: 6e-8, ks: 2e-8, s: 2.25,
    Ch: 1.76e-3, Cv: 5.73e-4, H0: 1400, t: 120, layout: 'sq', alpha: 0.85,
    useSmear: true, useWell: true, radialOnly: false, St: 3.5, doubleDrain: false,
  }, over || {});
  i.H = i.doubleDrain ? i.H0 / 2 : i.H0;
  return api.buildParams(i);
}

// 1) 当量直径：d_w = 2α(b+δ)/π
const p0 = demoP();
if (!near(p0.dw, 2 * 0.85 * (10 + 0.4) / Math.PI, 1e-9)) fail.push('d_w 计算式不符');
// 2) 因子：F_s=(k_h/k_s−1)ln s、F_r=π²L²k_h/(4q_w)
const Fs = (6e-8 / 2e-8 - 1) * Math.log(2.25);
if (!near(p0.Fs, Fs, 1e-12)) fail.push('F_s 计算式不符');
if (!near(p0.Fr, Math.PI * Math.PI * 2000 * 2000 * 6e-8 / (4 * 25), 1e-9)) fail.push('F_r 计算式不符');

// 3) 反解自洽：UOf(solveDe(p,U).de) 应等于目标 U
for (const U of [0.8, 0.9, 0.95]) {
  const sol = api.solveDe(p0, U);
  if (!sol.ok) { fail.push(`U=${U} 反解失败：${sol.reason}`); continue; }
  const Ugot = api.UOf(sol.de, p0.t * 86400, p0);
  if (!near(Ugot, U, 1e-6)) fail.push(`U=${U} 反解不自洽：UOf(de)=${(Ugot * 100).toFixed(3)}%`);
}
// 4) 反解单调：目标固结度越高，所需 d_e 越小
let prev = Infinity;
for (const U of [0.8, 0.85, 0.9, 0.95]) {
  const de = api.solveDe(p0, U).de;
  if (!(de < prev)) fail.push('solveDe 非单调（U=' + U + '）');
  prev = de;
}
// 5) 参数缺失时标 invalid，不与「无解」混同
for (const miss of ['dw', 'H', 'Ch']) {
  const p = demoP(); p[miss] = NaN;
  const sol = api.solveDe(p, 0.9);
  if (!(sol.ok === false && sol.reason === 'invalid')) fail.push(miss + ' 缺失未判 invalid');
}
const pNoCv = demoP({ radialOnly: false }); pNoCv.Cv = NaN;
if (!(api.solveDe(pNoCv, 0.9).reason === 'invalid')) fail.push('非直排式缺 C_v 未判 invalid');
// 6) 竖向已达标时单独报 vertical
const pFast = demoP({ t: 30000 }); // T_v≈0.76，竖向固结度已过 80%
const solV = api.solveDe(pFast, 0.8);
if (!(solV.ok === false && solV.reason === 'vertical')) fail.push('竖向已达标未报 vertical');

// 7) UOf 两种口径
const de = api.deOf(100, 'sq'), t = 120 * 86400;
const pR = demoP({ radialOnly: true, Cv: NaN });
if (!near(api.UOf(de, t, pR), api.UrOf(de, t, pR), 1e-12)) fail.push('直排式 UOf 未等于 Ur');
if (!near(api.UOf(de, t, p0), 1 - (1 - api.UzOf(t, p0)) * (1 - api.UrOf(de, t, p0)), 1e-12)) fail.push('UOf 合成式不符');

// 8) 达到目标的工期应使 UOf 回到目标值
const tReq = api.timeForTarget(100, p0, 0.9);
if (!isFinite(tReq)) fail.push('timeForTarget 返回非有限值');
else if (!near(api.UOf(api.deOf(100, 'sq'), tReq * 86400, p0), 0.9, 1e-6)) fail.push('timeForTarget 不自洽');

// 9) 固结系数换算 C=k(1+e0)/(a_v·γ_w)
const C = api.consolOf(6e-8, 1.41, 0.85);
const Cref = 1e5 / 9.81 * 6e-8 * 2.41 / 0.85;
if (!near(C, Cref, Cref * 0.001)) fail.push('consolOf 与 k(1+e0)/(a_v γ_w) 不符');
if (isFinite(api.consolOf(NaN, 1.41, 0.85)) || isFinite(api.consolOf(6e-8, -1, 0.85)) || isFinite(api.consolOf(6e-8, 1.41, 0))) fail.push('consolOf 非法输入未返回 NaN');

if (fail.length) { console.error('FAIL\n  ' + fail.join('\n  ')); process.exit(1); }
console.log('ok  calc: d_w/F_s/F_r 公式、solveDe 反解自洽与单调、invalid/vertical 分支、UOf 两口径、timeForTarget 自洽、consolOf 换算');
