# WireGuard VPN 官网

基于 Next.js 14 + Tailwind CSS + Framer Motion 构建的现代化 VPN 服务官网。

## 技术栈

- **框架**: Next.js 14 (React)
- **样式**: Tailwind CSS
- **动画**: Framer Motion
- **图表**: Recharts
- **图标**: Heroicons
- **语言**: TypeScript

## 开发

```bash
# 安装依赖
npm install

# 启动开发服务器
npm run dev

# 构建生产版本
npm run build

# 启动生产服务器
npm start
```

## 项目结构

```
src/
├── app/              # Next.js App Router
├── components/       # React 组件
│   ├── layout/      # 布局组件（导航栏、页脚等）
│   ├── home/        # 首页组件
│   ├── pricing/     # 定价页组件
│   └── dashboard/   # 控制面板组件
├── lib/             # 工具函数
└── styles/          # 全局样式
```

## 相关文档

- [设计文档](../../docs/officall-website.md)
- [计费系统设计](../../docs/billing-system-design.md)
- [技术架构设计](../../docs/netns-isolation-architecture.md)

