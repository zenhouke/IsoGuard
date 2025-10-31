/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  swcMinify: true,

  i18n: {
    locales: ['zh', 'en'],
    defaultLocale: 'zh',
  },

  images: {
    domains: [],
  },

  // 生产环境优化（注意：Turbopack不支持compiler配置，仅在常规webpack模式下生效）
  // compiler: {
  //   removeConsole: process.env.NODE_ENV === 'production',
  // },

  // Webpack 优化（仅在非Turbo模式下生效）
  webpack: (config, { dev, isServer }) => {
    if (dev && !isServer) {
      config.watchOptions = {
        poll: 1000,
        aggregateTimeout: 300,
        ignored: ['**/node_modules', '**/.git', '**/.next']
      }
    }
    return config
  }
}

module.exports = nextConfig

