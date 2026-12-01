# lucky front

两套前端：

```text
front/admin      管理后台
front/mini-app   C 端小程序 / H5
```

## admin

技术栈：

```text
Vue 3
Vite
TypeScript
Ant Design Vue
Pinia
```

开发：

```bash
cd front/admin
npm install
npm run dev
```

默认：

```text
端口 9374
代理 /console -> admin-gateway 9321
```

环境变量：

```text
VITE_DEFAULT_TENANT_ID
VITE_DEV_PROXY_TARGET
```

## mini-app

技术栈：

```text
uni-app
Vue 3
TypeScript
Pinia
```

开发：

```bash
cd front/mini-app
npm install

# H5
npm run dev:h5

# 微信小程序
npm run dev:mp-weixin
```

构建：

```bash
npm run build:h5
npm run build:mp-weixin
```

环境变量：

```text
VITE_DEV_PROXY_TARGET    H5 开发代理
VITE_MP_API_BASE_URL     微信小程序请求根地址
VITE_API_BASE_URL        可选统一覆盖
```

微信开发者工具开发时需要关闭合法域名校验；生产需要 HTTPS 域名和 request 合法域名。

## API 约定

当前前端配置的请求根路径：

```text
/gacha/api/v1
```

后端网关完成后，统一校对：

```text
购买 / 订单查询 / 支付回调
```

结果获取使用 HTTP：

```text
钱包购买：响应直接返回
外部支付：订单查询 + 短轮询
```

不使用 WebSocket。

## 目录

```text
front/
  admin/
  mini-app/
```
