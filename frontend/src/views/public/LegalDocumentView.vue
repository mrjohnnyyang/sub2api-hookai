<template>
  <div class="min-h-screen bg-gray-50 text-gray-900 dark:bg-dark-950 dark:text-white">
    <header class="border-b border-gray-200 bg-white/95 dark:border-dark-800 dark:bg-dark-900/95">
      <div class="mx-auto flex max-w-6xl items-center justify-between gap-4 px-4 py-4 sm:px-6">
        <RouterLink to="/home" class="flex min-w-0 items-center gap-3">
          <template v-if="settings">
            <span class="flex h-10 w-10 flex-shrink-0 items-center justify-center overflow-hidden rounded-xl bg-white shadow-sm ring-1 ring-gray-200 dark:bg-dark-800 dark:ring-dark-700">
              <img :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
            </span>
            <span class="truncate text-base font-semibold text-gray-950 dark:text-white">
              {{ siteName }}
            </span>
          </template>
          <template v-else>
            <span class="h-10 w-10 flex-shrink-0 animate-pulse rounded-xl bg-gray-200 dark:bg-dark-700" aria-hidden="true"></span>
            <span class="h-5 w-28 animate-pulse rounded bg-gray-200 dark:bg-dark-700" aria-hidden="true"></span>
          </template>
        </RouterLink>

        <nav class="hidden items-center gap-1 rounded-lg bg-gray-100 p-1 dark:bg-dark-800 md:flex">
          <RouterLink
            v-for="item in legalNavItems"
            :key="item.id"
            :to="`/legal/${item.id}`"
            class="rounded-md px-3 py-1.5 text-sm font-medium transition"
            :class="documentId === item.id
              ? 'bg-white text-gray-950 shadow-sm dark:bg-dark-700 dark:text-white'
              : 'text-gray-500 hover:text-gray-900 dark:text-dark-300 dark:hover:text-white'"
          >
            {{ item.title }}
          </RouterLink>
        </nav>

        <RouterLink
          to="/login"
          class="inline-flex flex-shrink-0 items-center justify-center rounded-lg bg-primary-600 px-4 py-2 text-sm font-semibold text-white shadow-sm shadow-primary-600/20 transition hover:bg-primary-700"
        >
          {{ t('home.login') }}
        </RouterLink>
      </div>
    </header>

    <main class="mx-auto max-w-5xl px-4 py-8 sm:px-6 lg:py-10">
      <div v-if="loading" class="flex min-h-[320px] items-center justify-center">
        <div class="h-8 w-8 animate-spin rounded-full border-b-2 border-primary-600"></div>
      </div>

      <section
        v-else-if="loadError"
        class="rounded-lg border border-red-200 bg-red-50 p-6 text-red-700 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-200"
      >
        <h1 class="text-lg font-semibold">{{ t('legal.loadFailed') }}</h1>
        <p class="mt-2 text-sm">{{ t('legal.retryLater') }}</p>
      </section>

      <section
        v-else-if="!currentDocument"
        class="rounded-lg border border-gray-200 bg-white p-6 dark:border-dark-700 dark:bg-dark-900"
      >
        <div class="flex items-start gap-3">
          <span class="flex h-10 w-10 flex-shrink-0 items-center justify-center rounded-md bg-gray-100 text-gray-600 dark:bg-dark-800 dark:text-dark-300">
            <Icon name="document" size="sm" />
          </span>
          <div>
            <h1 class="text-lg font-semibold text-gray-900 dark:text-white">{{ t('legal.notFound') }}</h1>
            <p class="mt-2 text-sm leading-6 text-gray-600 dark:text-dark-300">
              {{ t('legal.notFoundDescription') }}
            </p>
          </div>
        </div>
      </section>

      <article v-else>
        <div class="mb-8 border-b border-gray-200 pb-6 dark:border-dark-700">
          <div class="flex items-start gap-4">
            <span class="flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-md bg-primary-50 text-primary-700 dark:bg-primary-500/10 dark:text-primary-300">
              <Icon :name="documentIcon" size="md" />
            </span>
            <div class="min-w-0">
              <p class="text-sm font-medium text-primary-700 dark:text-primary-300">{{ documentTypeLabel }}</p>
              <h1 class="mt-2 break-words text-2xl font-bold tracking-normal text-gray-950 dark:text-white sm:text-3xl">
                {{ currentDocument.title }}
              </h1>
              <p v-if="updatedAt" class="mt-3 text-sm text-gray-500 dark:text-dark-400">
                {{ t('legal.updatedAt', { date: updatedAt }) }}
              </p>
            </div>
          </div>

          <div class="mt-6 rounded-lg border border-blue-200 bg-blue-50 p-4 text-sm leading-6 text-blue-800 dark:border-blue-500/30 dark:bg-blue-500/10 dark:text-blue-200">
            本服务不向中华人民共和国大陆地区提供，不面向位于中国大陆地区的用户开放注册、访问、购买或使用。
          </div>
        </div>

        <div
          v-if="hasContent"
          class="legal-document-content"
          v-html="renderedHtml"
        ></div>
        <div
          v-else
          class="rounded-lg border border-dashed border-gray-300 bg-white px-6 py-14 text-center text-sm text-gray-500 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-400"
        >
          {{ t('legal.empty') }}
        </div>
      </article>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { getLocale } from '@/i18n'
import { sanitizeUrl } from '@/utils/url'
import { useAppStore } from '@/stores/app'
import type { LoginAgreementDocument } from '@/types'
import zhAdminCompliance from '../../../../docs/legal/admin-compliance.zh.md?raw'
import enAdminCompliance from '../../../../docs/legal/admin-compliance.en.md?raw'

type LegalDocumentIcon = 'document' | 'shield' | 'globe' | 'cog'
type FallbackLegalDocument = LoginAgreementDocument & {
  aliases?: string[]
}

const route = useRoute()
const { t } = useI18n()
const appStore = useAppStore()
const settings = computed(() => appStore.cachedPublicSettings)
const loading = ref(!settings.value)
const loadError = ref(false)

marked.setOptions({
  breaks: true,
  gfm: true,
})

const documentId = computed(() => String(route.params.documentId || ''))
const isAdminComplianceDocument = computed(() => documentId.value === 'admin-compliance')

const legalNavItems = [
  { id: 'terms', title: '服务条款' },
  { id: 'privacy', title: '隐私政策' },
  { id: 'disclaimer', title: '免责声明' }
]

const termsContent = [
  '# 服务条款',
  '',
  '本服务条款适用于您访问、注册或使用芋圆 AI 提供的 AI API 中转、账户、计费、控制台及相关服务。使用本服务前，请完整阅读并确认您理解本条款。',
  '',
  '## 1. 总则与接受',
  '',
  '芋圆 AI 为开发者提供大语言模型 API 接入、中转、用量统计、余额管理和相关支持能力。本条款构成您与芋圆 AI 之间关于使用本服务的约定。',
  '',
  '当您完成注册、登录、创建 API Key、充值、发起 API 请求或继续使用本服务，即表示您已阅读、理解并同意受本条款约束。如您不同意本条款，或您的所在地法律不允许您使用本服务，请立即停止注册和使用。',
  '',
  '芋圆 AI 可根据业务、技术、上游服务或法律合规要求更新本条款。重大变更将通过页面公告、邮件或站内通知提示；变更生效后继续使用本服务，视为您接受更新后的条款。',
  '',
  '## 2. 地理限制与服务范围',
  '',
  '本服务不向中华人民共和国大陆地区（以下简称“中国大陆”）提供，不面向位于中国大陆地区的用户开放注册、访问、购买或使用。',
  '',
  '您注册或使用本服务，即声明并保证：您的注册所在地、经常居住地、实际访问地和主要使用地均不属于中国大陆地区。若您位于中国大陆地区，请不要注册、登录、购买或使用本服务。',
  '',
  '本服务面向中国香港、澳门、台湾地区以及北美、欧洲、东南亚、日本、韩国等未受限制国家和地区的用户提供。若您所在司法辖区禁止或限制使用本服务，您应自行停止使用。',
  '',
  '芋圆 AI 未以面向中国大陆地区用户提供互联网信息服务、生成式人工智能服务或相关数据处理服务为目的进行运营，也未向中国大陆地区用户承诺任何可用性、支持或合规资质。',
  '',
  '## 3. 账号注册与安全',
  '',
  '您注册账号时应提供真实、准确、完整的信息，包括有效邮箱地址、昵称以及必要的验证信息。您应保证自己已达到所在地法律规定的成年年龄，并具有订立和履行本条款所需的法律能力。',
  '',
  '您不得冒用他人身份、使用虚假信息、批量注册、转让账号、出租账号、出借账号或与第三方共享账号凭证。您应妥善保管密码、API Key、刷新令牌和其他凭证；因您保管不当造成的损失，由您自行承担。',
  '',
  '如您发现账号、API Key 或支付信息存在异常访问、泄露或滥用，应立即停止相关凭证并联系平台支持。芋圆 AI 有权基于安全风险临时冻结、限制或重置相关访问能力。',
  '',
  '## 4. 服务内容与 API 使用规则',
  '',
  '本服务提供 AI 大语言模型 API 中转、兼容接口、用量统计、余额扣费、模型路由、故障切换和相关控制台能力。具体能力、模型、价格和可用性以平台页面展示及实时配置为准。',
  '',
  '您在使用过程中应遵守以下规则：',
  '',
  '- 合法使用：不得利用本服务从事违反所在地法律法规、平台规则或第三方服务条款的活动。',
  '- 禁止滥用：不得攻击、扫描、压测、绕过限速、规避风控、批量爬取、扰乱服务或上游 API。',
  '- 禁止非法内容：不得生成、传播、存储或协助处理侵权、诈骗、恶意代码、仇恨、色情剥削、儿童安全相关违法内容或其他非法内容。',
  '- 禁止未经授权转售：未经芋圆 AI 书面许可，不得将 API 访问权限、账号、余额或服务能力转售、出租、分发给第三方。',
  '- 遵守上游限制：本服务可能连接 Google Gemini、Anthropic 等第三方模型或 API，您也应遵守相应上游服务条款和政策。',
  '',
  '若您违反上述规则，芋圆 AI 可根据风险程度采取限速、暂停请求、冻结账号、终止服务、清理凭证、拒绝退款或配合有权机关处理等措施。',
  '',
  '## 5. 付款、余额与退款',
  '',
  '本服务可采用预付费余额、订阅或其他平台展示的计费方式。API 调用费用会按照模型、请求量、Token 用量、附加能力或页面展示费率扣除；余额不足时，相关请求可能被拒绝。',
  '',
  '充值或购买完成后，除适用法律强制要求、平台明确承诺或经平台确认的服务异常外，因个人计划变化、误操作、未充分阅读价格说明、所在地限制或违反规则导致的退款申请，平台有权拒绝。',
  '',
  '如您需要申请退款，应提交订单信息、付款凭证、账号信息及平台要求的其他核验材料。订单超过支付渠道允许的原路退款期限时，可能需要提供与付款人一致的替代收款信息。',
  '',
  '对于存在欺诈、盗刷、洗钱、滥用优惠、违规调用、账号转售或规避风控嫌疑的订单，芋圆 AI 有权延迟处理、拒绝退款、冻结余额或采取进一步风控措施。',
  '',
  '## 6. 服务变更、暂停与终止',
  '',
  '芋圆 AI 可基于安全、合规、运营、上游供应、成本、产品升级或不可抗力原因，调整、暂停或终止部分或全部服务。对重大变更，平台将尽合理努力提前通知，但紧急安全或合规场景除外。',
  '',
  '您可以停止使用或申请注销账号。账号终止后，平台将按照《隐私政策》处理相关数据；涉及结算、争议处理、安全审计、法律保留义务的数据可能在必要期限内保留。',
  '',
  '若您违反本条款、上游政策、法律法规或对服务造成风险，芋圆 AI 可立即暂停或终止向您提供服务。保密、责任限制、争议解决、知识产权、合规承诺等条款在终止后继续有效。',
  '',
  '## 7. 用户内容与知识产权',
  '',
  '您通过 API 提交的输入内容，以及基于输入获得的输出内容，在适用法律和上游政策允许范围内归您或相应权利人所有。您应确保自己拥有提交、处理、使用和分发相关内容的合法权利。',
  '',
  '芋圆 AI 不会将您的 API 输入或输出主动用于训练自有 AI 模型，除非另有明确说明并取得必要授权。为提供服务所需，相关请求可能被转发至上游模型服务商处理。',
  '',
  '芋圆 AI 的软件、界面、商标、标识、文案、技术方案、配置系统和相关知识产权归平台或相应权利人所有。本条款不授予您任何未明示的知识产权许可。',
  '',
  '## 8. 第三方模型与上游服务',
  '',
  '本服务可能依赖第三方模型、云服务、支付服务、人机验证服务、邮件服务或其他基础设施。第三方服务的可用性、政策、价格、接口和模型能力可能发生变化，芋圆 AI 无法完全控制。',
  '',
  '您理解并同意，上游服务故障、限流、政策调整、模型下线、价格变化或地区限制，可能影响本服务的可用性、响应质量和计费表现。',
  '',
  '## 9. 责任限制',
  '',
  '在法律允许的最大范围内，芋圆 AI 不对以下事项承担责任：上游 API 故障或变更导致的中断；AI 输出的准确性、合法性、完整性或适用性；网络故障、自然灾害、政府行为、攻击或其他不可抗力；您违反法律、上游政策或本条款造成的损失；任何间接损失、利润损失、业务中断或数据丢失。',
  '',
  '除依法不得限制的责任外，芋圆 AI 对您承担的累计赔偿责任，不超过您在损失发生前 3 个月内实际向平台支付的服务费用总额。',
  '',
  '## 10. 适用法律与争议解决',
  '',
  '本条款的解释、履行和争议解决，适用芋圆 AI 运营主体所在地法律及可适用的强制性法律规则。',
  '',
  '发生争议时，双方应先通过书面沟通或平台支持渠道善意协商；协商未能解决的，任何一方可提交有管辖权的仲裁机构或法院处理。法律允许范围内，双方同意以个人身份解决争议，不以集体诉讼方式主张权利。',
  '',
  '## 11. 出口管制与制裁合规',
  '',
  '您不得将本服务、API Key、模型能力或相关技术提供给受适用制裁、出口管制或贸易限制的个人、实体、地区或用途。您应自行确认自己的使用场景符合适用法律和上游服务政策。',
  '',
  '## 12. 不可抗力',
  '',
  '因自然灾害、战争、政府行为、法律政策变化、网络基础设施故障、供应商中断、攻击事件、电力或通信故障等超出合理控制范围的原因导致服务延迟或无法履行的，受影响方不承担违约责任。',
  '',
  '## 13. 联系我们',
  '',
  '如您对本条款有疑问、需要提交合规请求或处理账号问题，请通过平台内客服渠道或官方支持邮箱联系芋圆 AI。'
].join('\n')

const privacyContent = [
  '# 隐私政策',
  '',
  '本隐私政策说明芋圆 AI 如何在您使用网站、API、控制台、支付、客服及相关服务时收集、使用、存储、共享和保护您的信息。',
  '',
  '## 1. 适用范围与地理限制',
  '',
  '本服务不向中国大陆地区提供。本隐私政策不适用于位于中华人民共和国大陆地区的用户，中国大陆地区用户不应注册、访问、购买或使用本服务。',
  '',
  '本政策适用于通过芋圆 AI 网站、API、控制台、邮件、支付渠道或客服渠道与我们交互的非中国大陆地区用户。如您所在地区法律对个人数据处理有强制要求，我们将在适用范围内遵守相关要求。',
  '',
  '## 2. 数据处理依据',
  '',
  '我们处理个人信息的依据包括：为履行与您的服务合同所必需；为保障账号、安全、风控、计费和服务稳定性的合法利益；为遵守法律义务；以及在适用场景下基于您的同意。',
  '',
  '## 3. 我们收集的信息',
  '',
  '### 3.1 您主动提供的信息',
  '',
  '- 账号信息：邮箱地址、昵称、密码哈希、登录验证信息及账号设置。',
  '- 支付与订单信息：充值记录、订单状态、支付渠道返回的必要交易信息。我们不保存完整银行卡号或支付卡安全码。',
  '- 支持请求：您通过客服、邮件或平台内工单提交的问题、截图、联系方式和沟通记录。',
  '',
  '### 3.2 自动收集的信息',
  '',
  '- API 使用日志：请求时间、模型名称、Token 用量、延迟、状态码、错误码、请求来源标识及必要的计费统计信息。',
  '- 设备与网络信息：IP 地址、浏览器类型、操作系统、语言、访问时间、登录状态、风险识别信号。',
  '- Cookie 与本地存储：用于维持登录状态、保存语言/主题偏好、执行人机验证和保障安全。',
  '',
  '### 3.3 我们默认不收集的信息',
  '',
  '- 您通过 API 发送的 Prompt 正文内容，除非为排障、风控或您主动提交支持请求所必需并经适当处理。',
  '- 模型返回的完整响应正文，除非您主动提供给客服或法律合规要求必须保留。',
  '- 精确地理位置、通讯录、相册、麦克风、摄像头等与本服务无关的设备权限数据。',
  '',
  '## 4. 信息用途',
  '',
  '我们会将收集的信息用于以下目的：',
  '',
  '- 创建和管理账号、登录状态、邮箱验证和安全验证。',
  '- 提供 API 中转、模型路由、用量统计、余额扣费和账单核对。',
  '- 检测异常流量、滥用、欺诈、攻击、违规调用和安全风险。',
  '- 发送服务通知、账单通知、安全提醒、重大条款或政策更新。',
  '- 响应客服请求、处理退款、排查故障和改进服务质量。',
  '- 遵守适用法律、监管、争议处理、审计或合法请求。',
  '',
  '我们不会出售您的个人信息，也不会将个人信息用于与本服务无关的第三方广告追踪。',
  '',
  '## 5. 信息共享',
  '',
  '我们仅在必要范围内与第三方共享信息：',
  '',
  '- 基础服务提供商：云服务、数据库、邮件、人机验证、支付处理、日志和安全风控服务商。',
  '- 上游 AI 服务：为完成 API 请求，您的请求内容可能被转发至 Google Gemini、Anthropic 等上游模型服务商处理，但我们不会主动向其提供您的账号密码或完整支付信息。',
  '- 法律与合规：在适用法律要求、争议处理、权利保护或有权机关合法请求下提供必要信息。',
  '- 业务转让：如发生合并、收购、资产转让或重组，相关用户信息可能作为服务连续性所需资产转移，并将在合理范围内通知用户。',
  '',
  '## 6. 数据存储与安全',
  '',
  '您的数据可能存储在中国大陆地区以外的云服务器或服务商系统中。我们会采用访问控制、传输加密、密码哈希、最小权限、日志审计和异常监控等措施保护数据安全。',
  '',
  '账号密码以单向哈希方式保存，我们无法还原您的明文密码。传输过程使用 TLS 等加密机制。尽管如此，互联网服务无法保证绝对安全，您也应妥善保管账号、密码、API Key 和设备环境。',
  '',
  '## 7. 数据保留',
  '',
  '- 账号数据：在账号存续期间保留；账号注销后，将在合理期限内删除或匿名化，但法律、争议处理、审计或安全要求另有规定的除外。',
  '- API 使用日志：通常保留 90 天，用于计费核对、安全审计、风控和故障排查。',
  '- 支付与财务记录：按照适用税务、会计、反欺诈或争议处理要求保留必要期限。',
  '- 客服记录：在处理请求、保障服务和防止滥用所需期限内保留。',
  '',
  '## 8. 您的权利',
  '',
  '在适用法律允许的范围内，您可以请求查阅、更正、删除、导出个人信息，撤回同意，注销账号，或限制特定处理活动。',
  '',
  '为保护账号安全，我们可能要求您完成身份验证后再处理相关请求。我们将在合理期限内响应；若因法律保留义务、安全、欺诈防控或争议处理需要无法立即删除，我们会说明原因。',
  '',
  '## 9. Cookie 政策',
  '',
  '我们使用必要 Cookie、本地存储和类似技术维持登录状态、保存偏好、执行人机验证、保障安全和改进体验。必要 Cookie 对服务运行不可或缺，通常无法关闭。',
  '',
  '我们不使用以跨站广告追踪为目的的第三方 Cookie。浏览器阻止 Cookie 或本地存储可能导致登录、验证或控制台功能不可用。',
  '',
  '## 10. 未成年人',
  '',
  '本服务不面向 18 岁以下未成年人。若我们发现未成年人注册或提交个人信息，将采取删除信息、关闭账号或限制使用等措施。',
  '',
  '## 11. 政策变更',
  '',
  '我们可能根据服务、法律或安全要求更新本隐私政策。重大变更将通过页面公告、邮件或站内通知提示。更新生效后继续使用本服务，视为您接受更新后的政策。',
  '',
  '## 12. 联系我们',
  '',
  '如您对隐私政策、数据权利或安全事项有疑问，请通过平台内客服渠道或官方支持邮箱联系芋圆 AI。'
].join('\n')

const disclaimerContent = [
  '# 免责声明',
  '',
  '请在使用芋圆 AI 前仔细阅读本免责声明。您注册、访问、购买或使用本服务，即表示您理解并接受以下说明。',
  '',
  '## 1. 中国大陆地区特别声明',
  '',
  '本服务不向中华人民共和国大陆地区（以下简称“中国大陆”）提供，亦不面向位于中国大陆地区的用户开放注册、访问、购买或使用。',
  '',
  '芋圆 AI 未以服务中国大陆地区用户为目的申请或持有中国大陆地区互联网信息服务、生成式人工智能服务备案、算法推荐备案、网络安全等级保护备案、数据出境安全评估等资质或手续。',
  '',
  '若位于中国大陆地区的用户无视本声明自行访问或使用本服务，相关法律责任、访问风险、账号损失、支付争议和后果由该用户自行承担。芋圆 AI 有权拒绝、限制或终止相关账号的服务。',
  '',
  '本特别声明不针对中国香港特别行政区、澳门特别行政区及台湾地区用户。',
  '',
  '## 2. 服务按现状提供',
  '',
  '本服务按“现状”和“现有可用”基础提供。除非法律强制要求或平台另有明确书面承诺，芋圆 AI 不对服务的连续性、无错误性、安全性、及时性、特定用途适用性、商业价值或结果可靠性作出明示或暗示保证。',
  '',
  '## 3. AI 输出内容免责',
  '',
  '本服务连接或代理的 AI 模型可能由 Google Gemini、Anthropic Claude 或其他第三方模型服务商提供。芋圆 AI 主要提供请求路由、协议兼容、计费和接入能力，不对 AI 输出内容的准确性、合法性、完整性、及时性或适当性作保证。',
  '',
  'AI 输出可能包含错误、遗漏、偏见、虚构信息、过期信息或不适合特定场景的内容。您在使用、发布、转发或依赖输出前，应自行审查并在必要时进行人工复核。',
  '',
  '请勿将 AI 输出直接作为法律、医疗、财务、投资、税务、安全或其他专业建议。因您依赖 AI 输出作出决策产生的后果，由您自行承担。',
  '',
  '## 4. 上游服务依赖风险',
  '',
  '本服务的可用性和能力可能依赖第三方上游 API、模型、云服务、支付渠道、人机验证或邮件服务。第三方服务商可能发生故障、维护、限流、政策变化、接口调整、模型下线、价格变化或地区限制。',
  '',
  '上述情况可能导致请求失败、响应质量变化、延迟上升、功能不可用、余额扣费异常或服务中断。芋圆 AI 将尽合理努力处理，但不对第三方行为或上游不可控变化承担保证责任。',
  '',
  '## 5. 可用性与服务连续性',
  '',
  '芋圆 AI 不承诺 100% 可用。计划维护、紧急维护、网络故障、攻击、上游中断、配置错误、数据中心故障、政策限制、不可抗力或用户自身网络环境均可能影响访问。',
  '',
  '您应根据自身业务重要性做好限流、重试、降级、备份、监控和人工复核机制，不应将本服务作为唯一不可替代的关键依赖。',
  '',
  '## 6. 安全风险',
  '',
  '我们会采取合理安全措施保护服务和数据，但互联网传输和账号使用始终存在风险。因用户设备被入侵、凭证泄露、API Key 管理不当、第三方攻击、网络嗅探、恶意软件或不可控安全事件导致的损失，芋圆 AI 在法律允许范围内不承担责任。',
  '',
  '## 7. 责任上限',
  '',
  '除依法不得排除或限制的责任外，芋圆 AI 对任何索赔、损失或争议承担的累计责任，不超过相关损失发生前 3 个月内您实际向芋圆 AI 支付的服务费用总额。',
  '',
  '芋圆 AI 不对间接损失、特殊损失、惩罚性损害、利润损失、业务中断、数据丢失、商誉损害或第三方索赔承担责任。',
  '',
  '## 8. 用户自担风险',
  '',
  '您理解并同意，使用本服务涉及以下风险并由您自行承担：所在地法律法规或平台规则限制；账号或 API Key 泄露；依赖 AI 输出导致的业务、研究、发布或个人决策损失；网络环境限制导致无法访问；违反上游条款或本平台规则造成的账号限制。',
  '',
  '## 9. 本声明的修改',
  '',
  '芋圆 AI 可根据服务、技术、上游政策或法律合规要求更新本免责声明。重大更新将通过页面公告、邮件或站内通知提示；继续使用本服务视为接受更新后的声明。',
  '',
  '## 10. 适用法律',
  '',
  '本声明受芋圆 AI 运营主体所在地法律及可适用的强制性法律规则约束。与本声明相关的争议，应按照《服务条款》中的争议解决机制处理。'
].join('\n')

const fallbackDocuments: FallbackLegalDocument[] = [
  {
    id: 'terms',
    title: '服务条款',
    content_md: termsContent
  },
  {
    id: 'privacy',
    aliases: ['privacy-policy'],
    title: '隐私政策',
    content_md: privacyContent
  },
  {
    id: 'disclaimer',
    title: '免责声明',
    content_md: disclaimerContent
  },
  {
    id: 'supported-regions',
    aliases: ['regions'],
    title: '支持的国家和地区',
    content_md: [
      '## 支持的国家和地区',
      '',
      '本服务不向中国大陆地区提供。注册即声明您不位于中国大陆地区。',
      '',
      '如您的所在地不允许使用本服务，或使用本服务会违反适用法律法规、平台规则或第三方服务条款，请立即停止注册或使用。'
    ].join('\n')
  }
]
const fallbackDocumentEntries = fallbackDocuments.flatMap((doc) => {
  const entries: Array<readonly [string, FallbackLegalDocument]> = [[doc.id, doc]]
  for (const alias of doc.aliases ?? []) {
    entries.push([alias, doc])
  }
  return entries
})
const fallbackDocumentById = new Map<string, FallbackLegalDocument>(fallbackDocumentEntries)
const documents = computed<LoginAgreementDocument[]>(() => {
  const configuredDocs = (settings.value?.login_agreement_documents ?? []).map((doc) => {
    const fallback = fallbackDocumentById.get(doc.id)
    if (fallback && !doc.content_md?.trim()) {
      return {
        ...doc,
        content_md: fallback.content_md
      }
    }
    return doc
  })
  const configuredIds = new Set(configuredDocs.map((doc) => doc.id))
  const missingFallbacks = fallbackDocuments.filter((doc) => !configuredIds.has(doc.id))
  return [...configuredDocs, ...missingFallbacks]
})
const siteName = computed(() => settings.value?.site_name || '芋圆 AI')
const siteLogo = computed(() => sanitizeUrl(settings.value?.site_logo || '', {
  allowRelative: true,
  allowDataUrl: true,
}))
const updatedAt = computed(() =>
  isAdminComplianceDocument.value ? '' : settings.value?.login_agreement_updated_at || ''
)
const documentTypeLabel = computed(() =>
  isAdminComplianceDocument.value ? t('legal.adminCompliance') : t('legal.loginAgreement')
)

const currentDocument = computed<LoginAgreementDocument | null>(() => {
  if (isAdminComplianceDocument.value) {
    return {
      id: 'admin-compliance',
      title: t('adminCompliance.title'),
      content_md: getLocale() === 'zh' ? zhAdminCompliance : enAdminCompliance
    }
  }
  const id = documentId.value
  if (!id) {
    return null
  }
  return documents.value.find((doc) => {
    const fallback = doc as FallbackLegalDocument
    return doc.id === id || fallback.aliases?.includes(id)
  }) ?? null
})

const hasContent = computed(() => Boolean(currentDocument.value?.content_md?.trim()))

const renderedHtml = computed(() => {
  const content = currentDocument.value?.content_md?.trim() || ''
  if (!content) {
    return ''
  }
  const html = marked.parse(content) as string
  return DOMPurify.sanitize(html)
})

const documentIcon = computed<LegalDocumentIcon>(() => {
  const title = currentDocument.value?.title || ''
  if (title.includes('政策') || title.includes('隐私')) {
    return 'shield'
  }
  if (title.includes('国家') || title.includes('地区')) {
    return 'globe'
  }
  if (title.includes('特定')) {
    return 'cog'
  }
  return 'document'
})

onMounted(async () => {
  loadError.value = false
  const loadedSettings = await appStore.fetchPublicSettings()
  if (!loadedSettings) {
    loadError.value = true
  }
  loading.value = false
})
</script>

<style scoped>
.legal-document-content {
  line-height: 1.75;
  overflow-wrap: anywhere;
  color: inherit;
}

.legal-document-content :deep(h1) {
  @apply mb-4 mt-8 border-b border-gray-200 pb-3 text-3xl font-bold dark:border-dark-700;
}

.legal-document-content :deep(h2) {
  @apply mb-3 mt-7 text-2xl font-bold;
}

.legal-document-content :deep(h3) {
  @apply mb-2 mt-6 text-xl font-semibold;
}

.legal-document-content :deep(h4) {
  @apply mb-2 mt-5 text-lg font-semibold;
}

.legal-document-content :deep(p) {
  @apply mb-4 text-gray-700 dark:text-dark-200;
}

.legal-document-content :deep(a) {
  @apply text-primary-600 underline underline-offset-4 hover:text-primary-700 dark:text-primary-300 dark:hover:text-primary-200;
}

.legal-document-content :deep(ul) {
  @apply mb-4 list-disc pl-6;
}

.legal-document-content :deep(ol) {
  @apply mb-4 list-decimal pl-6;
}

.legal-document-content :deep(li) {
  @apply mb-1 text-gray-700 dark:text-dark-200;
}

.legal-document-content :deep(blockquote) {
  @apply my-5 border-l-4 border-gray-300 pl-4 text-gray-600 dark:border-dark-600 dark:text-dark-300;
}

.legal-document-content :deep(code) {
  @apply rounded bg-gray-100 px-1.5 py-0.5 font-mono text-sm dark:bg-dark-800;
}

.legal-document-content :deep(pre) {
  @apply my-5 overflow-x-auto rounded-lg bg-gray-950 p-4 text-gray-100;
}

.legal-document-content :deep(pre code) {
  @apply bg-transparent p-0 text-inherit;
}

.legal-document-content :deep(table) {
  @apply my-5 block w-full overflow-x-auto border-collapse;
}

.legal-document-content :deep(th) {
  @apply border border-gray-300 bg-gray-50 px-3 py-2 text-left font-semibold dark:border-dark-600 dark:bg-dark-800;
}

.legal-document-content :deep(td) {
  @apply border border-gray-300 px-3 py-2 dark:border-dark-600;
}

.legal-document-content :deep(img) {
  @apply my-5 h-auto max-w-full rounded-lg;
}

.legal-document-content :deep(hr) {
  @apply my-7 border-gray-200 dark:border-dark-700;
}
</style>
