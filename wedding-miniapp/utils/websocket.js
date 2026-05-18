/**
 * WebSocket 实时通信模块
 * 用于摇一摇排行榜、签到实时看板、祝福上墙等场景
 */

const WS_BASE = 'wss://ws.weddingjoy.com';

// 心跳间隔 30s
const HEARTBEAT_INTERVAL = 30000;
// 重连间隔基数（指数退避）
const RECONNECT_BASE = 2000;
// 最大重连间隔 10s
const RECONNECT_MAX = 10000;

class WebSocketManager {
  constructor() {
    this.socketTask = null;
    this.reconnectTimer = null;
    this.heartbeatTimer = null;
    this.reconnectCount = 0;
    this.listeners = new Map();
    this.url = '';
    this.isConnected = false;
    this.isManualClose = false;
  }

  /**
   * 建立 WebSocket 连接
   * @param {string} path - WebSocket 路径（如 '/shake'）
   * @param {Object} params - 查询参数（自动拼接到 URL）
   */
  connect(path, params = {}) {
    if (this.socketTask && this.isConnected) {
      return;
    }

    const token = wx.getStorageSync('access_token');
    const queryString = Object.entries({
      token,
      ...params,
    })
      .map(([k, v]) => `${k}=${encodeURIComponent(v)}`)
      .join('&');

    this.url = `${WS_BASE}${path}?${queryString}`;
    this.isManualClose = false;

    this.socketTask = wx.connectSocket({
      url: this.url,
      header: {},
      protocols: [],
      success: () => {
        console.log('[WS] Connecting to:', path);
      },
      fail: (err) => {
        console.error('[WS] Connect failed:', err);
        this.scheduleReconnect(path, params);
      },
    });

    this.socketTask.onOpen(() => {
      console.log('[WS] Connected');
      this.isConnected = true;
      this.reconnectCount = 0;
      this.startHeartbeat();
      this.emit('open');
    });

    this.socketTask.onMessage((res) => {
      try {
        const msg = JSON.parse(res.data);
        const { type, data } = msg;
        // 触发事件监听
        if (type && this.listeners.has(type)) {
          this.listeners.get(type).forEach((cb) => cb(data));
        }
        // 通用 message 事件
        this.emit('message', msg);
      } catch (e) {
        // 非 JSON 消息（如心跳响应）
        if (res.data === 'pong') {
          // 心跳正常
        }
      }
    });

    this.socketTask.onClose(() => {
      console.log('[WS] Closed');
      this.isConnected = false;
      this.stopHeartbeat();

      if (!this.isManualClose) {
        this.scheduleReconnect(path, params);
      }
    });

    this.socketTask.onError((err) => {
      console.error('[WS] Error:', err);
      this.isConnected = false;
      this.stopHeartbeat();

      if (!this.isManualClose) {
        this.scheduleReconnect(path, params);
      }
    });
  }

  /**
   * 发送消息
   * @param {Object} data - 要发送的数据
   */
  send(data) {
    if (!this.socketTask || !this.isConnected) {
      console.warn('[WS] Not connected, message dropped');
      return false;
    }
    this.socketTask.send({
      data: typeof data === 'string' ? data : JSON.stringify(data),
      success: () => {},
      fail: (err) => {
        console.error('[WS] Send failed:', err);
      },
    });
    return true;
  }

  /**
   * 注册事件监听
   * @param {string} event - 事件类型
   * @param {Function} callback - 回调函数
   */
  on(event, callback) {
    if (!this.listeners.has(event)) {
      this.listeners.set(event, []);
    }
    this.listeners.get(event).push(callback);
  }

  /**
   * 移除事件监听
   * @param {string} event - 事件类型
   * @param {Function} callback - 要移除的回调
   */
  off(event, callback) {
    if (!this.listeners.has(event)) return;
    const cbs = this.listeners.get(event);
    const idx = cbs.indexOf(callback);
    if (idx > -1) cbs.splice(idx, 1);
    if (cbs.length === 0) this.listeners.delete(event);
  }

  /**
   * 触发事件
   */
  emit(event, data) {
    if (this.listeners.has(event)) {
      this.listeners.get(event).forEach((cb) => cb(data));
    }
  }

  /**
   * 关闭连接
   */
  close() {
    this.isManualClose = true;
    this.stopHeartbeat();
    clearTimeout(this.reconnectTimer);

    if (this.socketTask) {
      this.socketTask.close();
      this.socketTask = null;
    }
    this.isConnected = false;
    this.listeners.clear();
  }

  /**
   * 心跳保活
   */
  startHeartbeat() {
    this.stopHeartbeat();
    this.heartbeatTimer = setInterval(() => {
      this.send('ping');
    }, HEARTBEAT_INTERVAL);
  }

  stopHeartbeat() {
    if (this.heartbeatTimer) {
      clearInterval(this.heartbeatTimer);
      this.heartbeatTimer = null;
    }
  }

  /**
   * 断线重连（指数退避）
   */
  scheduleReconnect(path, params) {
    if (this.isManualClose) return;

    clearTimeout(this.reconnectTimer);
    this.reconnectCount++;

    const delay = Math.min(
      RECONNECT_BASE * Math.pow(1.5, this.reconnectCount - 1),
      RECONNECT_MAX
    );

    console.log(`[WS] Reconnecting in ${delay}ms (attempt ${this.reconnectCount})`);

    this.reconnectTimer = setTimeout(() => {
      this.connect(path, params);
    }, delay);
  }
}

// 单例模式
const wsManager = new WebSocketManager();

module.exports = wsManager;
