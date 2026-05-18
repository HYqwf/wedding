const fs = require('fs');
const path = require('path');
const zlib = require('zlib');

function createPNG(filepath, r, g, b, size) {
  size = size || 81;
  var width = size, height = size;
  var center = size / 2, radius = size * 0.38;
  var rawData = Buffer.alloc(height * (1 + width * 4));
  var offset = 0;
  for (var y = 0; y < height; y++) {
    rawData[offset++] = 0;
    for (var x = 0; x < width; x++) {
      var dx = x - center + 0.5, dy = y - center + 0.5;
      var dist = Math.sqrt(dx * dx + dy * dy);
      if (dist <= radius - 1.5) {
        rawData[offset++] = r; rawData[offset++] = g; rawData[offset++] = b; rawData[offset++] = 255;
      } else if (dist <= radius) {
        var a = Math.round(255 * (radius - dist) / 1.5);
        rawData[offset++] = r; rawData[offset++] = g; rawData[offset++] = b; rawData[offset++] = a;
      } else {
        rawData[offset++] = 0; rawData[offset++] = 0; rawData[offset++] = 0; rawData[offset++] = 0;
      }
    }
  }
  function crc32(buf) {
    var c = 0xFFFFFFFF;
    for (var i = 0; i < buf.length; i++) { c ^= buf[i]; for (var j = 0; j < 8; j++) c = (c >>> 1) ^ (c & 1 ? 0xEDB88320 : 0); }
    return (c ^ 0xFFFFFFFF) >>> 0;
  }
  function makeChunk(type, data) {
    var len = Buffer.alloc(4); len.writeUInt32BE(data.length);
    var td = Buffer.concat([Buffer.from(type), data]);
    var crc = Buffer.alloc(4); crc.writeUInt32BE(crc32(td));
    return Buffer.concat([len, td, crc]);
  }
  var ihdr = Buffer.alloc(13);
  ihdr.writeUInt32BE(width, 0); ihdr.writeUInt32BE(height, 4); ihdr[8] = 8; ihdr[9] = 6;
  var png = Buffer.concat([
    Buffer.from([137, 80, 78, 71, 13, 10, 26, 10]),
    makeChunk('IHDR', ihdr),
    makeChunk('IDAT', zlib.deflateSync(rawData)),
    makeChunk('IEND', Buffer.alloc(0))
  ]);
  fs.writeFileSync(filepath, png);
  console.log('  Created ' + filepath + ' (' + png.length + ' bytes)');
}

var base = path.join('C:', 'Users', 'wendy', 'WorkBuddy', '2026-05-14-task-1', 'wedding-miniapp');
var iconsDir = path.join(base, 'static', 'icons');
var imagesDir = path.join(base, 'static', 'images');
fs.mkdirSync(iconsDir, { recursive: true });
fs.mkdirSync(imagesDir, { recursive: true });

var gray = [180, 178, 169], pink = [212, 83, 126];
var icons = [
  ['home.png', gray], ['home-active.png', pink],
  ['wish.png', gray], ['wish-active.png', pink],
  ['photo.png', gray], ['photo-active.png', pink],
  ['profile.png', gray], ['profile-active.png', pink],
];

console.log('Generating tab bar icons...');
icons.forEach(function(item) {
  createPNG(path.join(iconsDir, item[0]), item[1][0], item[1][1], item[1][2]);
});

// Share cover
console.log('Generating share cover...');
var w = 500, h = 400;
var raw = Buffer.alloc(h * (1 + w * 4));
var off = 0;
for (var y = 0; y < h; y++) {
  raw[off++] = 0;
  for (var x = 0; x < w; x++) {
    var t = y / h;
    var rv = Math.round(212 + (255 - 212) * t);
    var gv = Math.round(83 + (245 - 83) * t);
    var bv = Math.round(126 + (247 - 126) * t);
    var ddx = (x - w / 2) / (w / 2), ddy = (y - h / 2) / (h / 2);
    var v = Math.max(0, 1 - (ddx * ddx + ddy * ddy) * 0.3);
    raw[off++] = Math.round(rv * v);
    raw[off++] = Math.round(gv * v);
    raw[off++] = Math.round(bv * v);
    raw[off++] = 255;
  }
}
function crc32(buf) {
  var c = 0xFFFFFFFF;
  for (var i = 0; i < buf.length; i++) { c ^= buf[i]; for (var j = 0; j < 8; j++) c = (c >>> 1) ^ (c & 1 ? 0xEDB88320 : 0); }
  return (c ^ 0xFFFFFFFF) >>> 0;
}
function makeChunk(type, data) {
  var len = Buffer.alloc(4); len.writeUInt32BE(data.length);
  var td = Buffer.concat([Buffer.from(type), data]);
  var crc = Buffer.alloc(4); crc.writeUInt32BE(crc32(td));
  return Buffer.concat([len, td, crc]);
}
var ihdr2 = Buffer.alloc(13);
ihdr2.writeUInt32BE(w, 0); ihdr2.writeUInt32BE(h, 4); ihdr2[8] = 8; ihdr2[9] = 6;
var coverPng = Buffer.concat([
  Buffer.from([137, 80, 78, 71, 13, 10, 26, 10]),
  makeChunk('IHDR', ihdr2),
  makeChunk('IDAT', zlib.deflateSync(raw)),
  makeChunk('IEND', Buffer.alloc(0))
]);
var coverPath = path.join(imagesDir, 'share-cover.png');
fs.writeFileSync(coverPath, coverPng);
console.log('  Created ' + coverPath + ' (' + coverPng.length + ' bytes)');
console.log('Done!');
