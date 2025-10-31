import Head from 'next/head';
import Link from 'next/link';
import { useRouter } from 'next/router';
import { GetStaticProps } from 'next';
import { useI18n, type Locale } from '../lib/i18n/context';

interface NotFoundPageProps {
  initialLocale: Locale;
}

export default function NotFoundPage({ initialLocale }: NotFoundPageProps) {
  const router = useRouter();
  const { t } = useI18n();

  return (
    <>
      <Head>
        <title>404 - 页面未找到 | WireGuard VPN</title>
        <meta name="description" content="抱歉，您访问的页面不存在" />
      </Head>

      <div className="min-h-screen bg-gradient-to-br from-primary-50 via-secondary-50 to-accent-50 flex items-center justify-center px-4">
        <div className="max-w-2xl w-full text-center">
          {/* 404 动画数字 */}
          <div className="mb-8 relative">
            <div className="text-[180px] font-bold text-primary-200 leading-none select-none">
              404
            </div>
            <div className="absolute inset-0 flex items-center justify-center">
              <div className="w-32 h-32 bg-white rounded-full shadow-2xl flex items-center justify-center animate-bounce">
                <svg
                  className="w-16 h-16 text-primary-600"
                  fill="none"
                  viewBox="0 0 24 24"
                  stroke="currentColor"
                >
                  <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeWidth={2}
                    d="M9.172 16.172a4 4 0 015.656 0M9 10h.01M15 10h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
                  />
                </svg>
              </div>
            </div>
          </div>

          {/* 错误信息 */}
          <div className="mb-8">
            <h1 className="text-4xl md:text-5xl font-bold text-gray-900 mb-4">
              页面未找到
            </h1>
            <p className="text-lg text-gray-600 mb-2">
              抱歉，您访问的页面不存在或已被移除
            </p>
            <p className="text-sm text-gray-500">
              请检查 URL 是否正确，或返回首页继续浏览
            </p>
          </div>

          {/* 操作按钮 */}
          <div className="flex flex-col sm:flex-row items-center justify-center gap-4 mb-12">
            <Link
              href="/"
              className="inline-flex items-center px-6 py-3 border border-transparent text-base font-medium rounded-lg text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors shadow-lg"
            >
              <svg
                className="w-5 h-5 mr-2"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
              >
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={2}
                  d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6"
                />
              </svg>
              返回首页
            </Link>

            <button
              onClick={() => router.back()}
              className="inline-flex items-center px-6 py-3 border-2 border-gray-300 text-base font-medium rounded-lg text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors"
            >
              <svg
                className="w-5 h-5 mr-2"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
              >
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={2}
                  d="M10 19l-7-7m0 0l7-7m-7 7h18"
                />
              </svg>
              返回上一页
            </button>
          </div>


          {/* 帮助信息 */}
          <div className="mt-8 text-sm text-gray-500">
            如果您认为这是一个错误，请
            <a
              href="mailto:support@example.com"
              className="text-primary-600 hover:text-primary-700 font-medium ml-1"
            >
              联系我们
            </a>
          </div>
        </div>
      </div>
    </>
  );
}

export const getStaticProps: GetStaticProps = async ({ locale }) => {
  const currentLocale = (locale || 'zh') as Locale;

  return {
    props: {
      initialLocale: currentLocale,
    },
  };
};

