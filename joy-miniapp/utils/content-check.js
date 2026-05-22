/**
 * 内容安全检测工具
 * 使用微信原生 msgSecCheck 和 imgSecCheck 进行内容审核
 */

const { post } = require('./request');

/**
 * 文本安全检测
 * @param {string} content - 待检测文本
 * @returns {Promise<boolean>} true = 安全, false = 不安全
 */
const checkTextSafe = (content) => {
  if (!content || !content.trim()) return Promise.resolve(true);

  return post('/content/check-text', { content })
    .then(() => true)
    .catch((err) => {
      console.warn('Text check failed:', err.message);
      return false;
    });
};

/**
 * 图片安全检测
 * @param {string} tempFilePath - 本地临时文件路径
 * @returns {Promise<boolean>} true = 安全, false = 不安全
 */
const checkImageSafe = (tempFilePath) => {
  return new Promise((resolve) => {
    wx.getFileSystemManager().readFile({
      filePath: tempFilePath,
      encoding: 'base64',
      success: (fileRes) => {
        post('/content/check-image', {
          media: fileRes.data,
          mediaType: 2,
        })
          .then(() => resolve(true))
          .catch(() => resolve(false));
      },
      fail: () => {
        // 读取失败时不阻塞流程，默认通过
        console.warn('Read file for image check failed');
        resolve(true);
      },
    });
  });
};

/**
 * 文本长度限制
 * @param {string} text - 输入文本
 * @param {number} maxLen - 最大长度
 * @returns {string} 截断后的文本
 */
const truncateText = (text, maxLen) => {
  if (!text) return '';
  return text.length > maxLen ? text.slice(0, maxLen) : text;
};

module.exports = {
  checkTextSafe,
  checkImageSafe,
  truncateText,
};
