<template>
  <div class="min-h-screen">
    <!-- 顶栏 -->
    <header
      class="sticky top-0 z-30 border-b border-neutral-200 bg-white/90 backdrop-blur dark:border-neutral-800 dark:bg-neutral-900/90"
    >
      <div class="mx-auto flex max-w-5xl flex-wrap items-center gap-3 px-4 py-3">
        <a href="#" class="text-xl font-bold tracking-tight" @click.prevent="query = ''">
          MyNav
        </a>

        <!-- 搜索 -->
        <div class="relative min-w-0 flex-1">
          <input
            v-model="query"
            type="search"
            placeholder="搜索站点名称、网址或描述…"
            class="w-full rounded-full border border-neutral-300 bg-neutral-100 px-4 py-2 text-sm outline-none focus:border-neutral-500 dark:border-neutral-700 dark:bg-neutral-800 dark:focus:border-neutral-400"
          />
          <button
            v-if="query"
            class="absolute right-2 top-1/2 -translate-y-1/2 rounded-full px-2 text-neutral-500 hover:text-neutral-800 dark:hover:text-neutral-200"
            title="清除搜索"
            @click="query = ''"
          >
            ✕
          </button>
        </div>

        <!-- 主题切换 -->
        <button
          class="rounded-full border border-neutral-300 px-3 py-1.5 text-sm dark:border-neutral-700"
          :title="'当前主题：' + themeLabel"
          @click="cycleTheme"
        >
          {{ themeIcon }} {{ themeLabel }}
        </button>

        <template v-if="auth.logged_in">
          <button
            class="rounded-full border border-neutral-300 px-3 py-1.5 text-sm dark:border-neutral-700"
            @click="settingsOpen = true"
          >
            设置
          </button>
          <span class="hidden text-sm text-neutral-500 sm:inline dark:text-neutral-400">
            {{ auth.username }}
          </span>
          <button
            class="rounded-full bg-neutral-800 px-3 py-1.5 text-sm text-white dark:bg-neutral-200 dark:text-neutral-900"
            @click="doLogout"
          >
            退出登录
          </button>
        </template>
        <button
          v-else
          class="rounded-full bg-neutral-800 px-4 py-1.5 text-sm text-white dark:bg-neutral-200 dark:text-neutral-900"
          @click="loginOpen = true"
        >
          登录
        </button>
      </div>
    </header>

    <main class="mx-auto max-w-5xl px-4 pb-16 pt-6">
      <!-- 加载 / 错误 -->
      <div v-if="loading" class="py-16 text-center text-neutral-500">加载中…</div>
      <div v-else-if="loadError" class="py-16 text-center">
        <p class="text-red-500">{{ loadError }}</p>
        <button
          class="mt-4 rounded-full border border-neutral-300 px-4 py-1.5 text-sm dark:border-neutral-700"
          @click="loadAll"
        >
          重新加载
        </button>
      </div>

      <template v-else>
        <!-- 搜索结果 -->
        <section v-if="query.trim()">
          <h2 class="mb-4 text-lg font-semibold">
            搜索“{{ query.trim() }}” · {{ searchResults.length }} 个结果
          </h2>
          <p v-if="!searchResults.length" class="py-8 text-center text-neutral-500">
            没有找到匹配的站点
          </p>
          <div v-else :class="gridClass">
            <SiteCard
              v-for="site in searchResults"
              :key="site.id"
              :site="site"
              :style-mode="iconStyle"
              :editable="auth.logged_in"
              @edit="openSiteDialog('edit', site)"
              @remove="askDeleteSite(site)"
            />
          </div>
        </section>

        <!-- 分组列表 -->
        <template v-else>
          <section
            v-for="group in groups"
            :key="group.id"
            class="mb-8"
            @dragover.prevent="onGroupDragOver($event, group)"
            @drop="onGroupDrop($event, group)"
          >
            <div class="mb-3 flex items-center gap-2">
              <span
                v-if="auth.logged_in"
                class="cursor-grab touch-none select-none text-neutral-400"
                title="拖动排序分组"
                draggable="true"
                @dragstart="onGroupDragStart($event, group)"
                @dragend="dragGroupId = null"
              >
                ⠿
              </span>
              <h2 class="text-lg font-semibold">{{ group.name }}</h2>
              <span class="text-sm text-neutral-400">{{ group.sites.length }} 个站点</span>
              <template v-if="auth.logged_in">
                <button
                  class="ml-auto rounded-full border border-neutral-300 px-3 py-1 text-xs dark:border-neutral-700"
                  @click="openSiteDialog('add', null, group.id)"
                >
                  ＋ 添加站点
                </button>
                <button
                  class="rounded-full border border-neutral-300 px-3 py-1 text-xs dark:border-neutral-700"
                  @click="openGroupDialog('edit', group)"
                >
                  编辑
                </button>
                <button
                  class="rounded-full border border-red-300 px-3 py-1 text-xs text-red-500 dark:border-red-800"
                  @click="askDeleteGroup(group)"
                >
                  删除
                </button>
              </template>
            </div>

            <p
              v-if="!group.sites.length"
              class="rounded-2xl border border-dashed border-neutral-300 py-8 text-center text-sm text-neutral-400 dark:border-neutral-700"
              :class="{ 'border-neutral-500 bg-neutral-200/50 dark:bg-neutral-800/50': dropGroupId === group.id && dragSite }"
            >
              该分组暂无站点
              <span v-if="auth.logged_in">，拖入站点或点击“添加站点”</span>
            </p>
            <div v-else :class="gridClass">
              <SiteCard
                v-for="site in group.sites"
                :key="site.id"
                :site="site"
                :style-mode="iconStyle"
                :editable="auth.logged_in"
                :drag-over="dropSiteId === site.id"
                @edit="openSiteDialog('edit', site)"
                @remove="askDeleteSite(site)"
                @dragstart="onSiteDragStart($event, site, group.id)"
                @dragend="clearDrag"
                @dragover="onSiteDragOver($event, site, group.id)"
                @drop="onSiteDrop($event, site, group.id)"
              />
            </div>
          </section>

          <!-- 空状态 -->
          <div v-if="!groups.length" class="py-16 text-center text-neutral-500">
            <p class="text-lg">还没有任何分组和站点</p>
            <p v-if="auth.logged_in" class="mt-2 text-sm">点击下方按钮创建第一个分组</p>
            <p v-else class="mt-2 text-sm">请登录后添加内容</p>
          </div>

          <!-- 新增分组 -->
          <button
            v-if="auth.logged_in"
            class="rounded-full border border-dashed border-neutral-400 px-4 py-2 text-sm dark:border-neutral-600"
            @click="openGroupDialog('add')"
          >
            ＋ 新建分组
          </button>
        </template>
      </template>
    </main>

    <!-- 登录 / 首次设置弹窗 -->
    <div
      v-if="loginOpen"
      class="fixed inset-0 z-40 flex items-center justify-center bg-black/40 p-4"
      @click.self="loginOpen = false"
    >
      <div class="w-full max-w-sm rounded-2xl bg-white p-6 shadow-xl dark:bg-neutral-800">
        <h3 class="mb-4 text-lg font-semibold">
          {{ needsSetup ? '首次设置管理员账号' : '登录 MyNav' }}
        </h3>
        <form @submit.prevent="needsSetup ? doSetup() : doLogin()">
          <label class="mb-3 block text-sm">
            用户名
            <input
              v-model="loginForm.username"
              type="text"
              required
              autocomplete="username"
              class="mt-1 w-full rounded-xl border border-neutral-300 bg-transparent px-3 py-2 outline-none focus:border-neutral-500 dark:border-neutral-600"
            />
          </label>
          <label class="mb-3 block text-sm">
            密码
            <input
              v-model="loginForm.password"
              type="password"
              required
              :minlength="needsSetup ? 4 : undefined"
              autocomplete="new-password"
              class="mt-1 w-full rounded-xl border border-neutral-300 bg-transparent px-3 py-2 outline-none focus:border-neutral-500 dark:border-neutral-600"
            />
          </label>
          <label v-if="needsSetup" class="mb-4 block text-sm">
            确认密码
            <input
              v-model="loginForm.confirm"
              type="password"
              required
              minlength="4"
              autocomplete="new-password"
              class="mt-1 w-full rounded-xl border border-neutral-300 bg-transparent px-3 py-2 outline-none focus:border-neutral-500 dark:border-neutral-600"
            />
          </label>
          <p v-if="authError" class="mb-3 text-sm text-red-500">{{ authError }}</p>
          <div class="flex justify-end gap-2">
            <button
              type="button"
              class="rounded-full px-4 py-2 text-sm"
              @click="loginOpen = false"
            >
              取消
            </button>
            <button
              type="submit"
              :disabled="authBusy"
              class="rounded-full bg-neutral-800 px-5 py-2 text-sm text-white disabled:opacity-50 dark:bg-neutral-200 dark:text-neutral-900"
            >
              {{ needsSetup ? '创建管理员' : '登录' }}
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- 分组弹窗 -->
    <div
      v-if="groupDialog.open"
      class="fixed inset-0 z-40 flex items-center justify-center bg-black/40 p-4"
      @click.self="groupDialog.open = false"
    >
      <div class="w-full max-w-sm rounded-2xl bg-white p-6 shadow-xl dark:bg-neutral-800">
        <h3 class="mb-4 text-lg font-semibold">
          {{ groupDialog.mode === 'add' ? '新建分组' : '编辑分组' }}
        </h3>
        <form @submit.prevent="saveGroup">
          <label class="mb-4 block text-sm">
            分组名称
            <input
              v-model="groupDialog.name"
              type="text"
              required
              maxlength="50"
              class="mt-1 w-full rounded-xl border border-neutral-300 bg-transparent px-3 py-2 outline-none focus:border-neutral-500 dark:border-neutral-600"
            />
          </label>
          <p v-if="formError" class="mb-3 text-sm text-red-500">{{ formError }}</p>
          <div class="flex justify-end gap-2">
            <button type="button" class="rounded-full px-4 py-2 text-sm" @click="groupDialog.open = false">
              取消
            </button>
            <button
              type="submit"
              class="rounded-full bg-neutral-800 px-5 py-2 text-sm text-white dark:bg-neutral-200 dark:text-neutral-900"
            >
              保存
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- 站点弹窗 -->
    <div
      v-if="siteDialog.open"
      class="fixed inset-0 z-40 flex items-center justify-center bg-black/40 p-4"
      @click.self="siteDialog.open = false"
    >
      <div class="w-full max-w-md rounded-2xl bg-white p-6 shadow-xl dark:bg-neutral-800">
        <h3 class="mb-4 text-lg font-semibold">
          {{ siteDialog.mode === 'add' ? '添加站点' : '编辑站点' }}
        </h3>
        <form @submit.prevent="saveSite">
          <label class="mb-3 block text-sm">
            所属分组
            <select
              v-model="siteDialog.group_id"
              required
              class="mt-1 w-full rounded-xl border border-neutral-300 bg-transparent px-3 py-2 outline-none focus:border-neutral-500 dark:border-neutral-600 dark:bg-neutral-800"
            >
              <option v-for="g in groups" :key="g.id" :value="g.id">{{ g.name }}</option>
            </select>
          </label>
          <label class="mb-3 block text-sm">
            标题
            <input
              v-model="siteDialog.title"
              type="text"
              required
              maxlength="100"
              class="mt-1 w-full rounded-xl border border-neutral-300 bg-transparent px-3 py-2 outline-none focus:border-neutral-500 dark:border-neutral-600"
            />
          </label>
          <label class="mb-3 block text-sm">
            网址
            <input
              v-model="siteDialog.url"
              type="text"
              required
              placeholder="https://example.com"
              class="mt-1 w-full rounded-xl border border-neutral-300 bg-transparent px-3 py-2 outline-none focus:border-neutral-500 dark:border-neutral-600"
            />
          </label>
          <label class="mb-3 block text-sm">
            描述
            <input
              v-model="siteDialog.description"
              type="text"
              maxlength="200"
              placeholder="可选，一句话介绍"
              class="mt-1 w-full rounded-xl border border-neutral-300 bg-transparent px-3 py-2 outline-none focus:border-neutral-500 dark:border-neutral-600"
            />
          </label>
          <label class="mb-4 block text-sm">
            图标
            <input
              v-model="siteDialog.icon"
              type="text"
              maxlength="200"
              placeholder="可选：图片链接、单个 emoji 或字母，留空自动取标题首字"
              class="mt-1 w-full rounded-xl border border-neutral-300 bg-transparent px-3 py-2 outline-none focus:border-neutral-500 dark:border-neutral-600"
            />
          </label>
          <div class="mb-4 flex items-center gap-3 text-sm text-neutral-500">
            <span>预览：</span>
            <SiteIcon :icon="siteDialog.icon" :title="siteDialog.title || '站点'" size="md" />
          </div>
          <p v-if="formError" class="mb-3 text-sm text-red-500">{{ formError }}</p>
          <div class="flex justify-end gap-2">
            <button type="button" class="rounded-full px-4 py-2 text-sm" @click="siteDialog.open = false">
              取消
            </button>
            <button
              type="submit"
              class="rounded-full bg-neutral-800 px-5 py-2 text-sm text-white dark:bg-neutral-200 dark:text-neutral-900"
            >
              保存
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- 设置弹窗 -->
    <div
      v-if="settingsOpen"
      class="fixed inset-0 z-40 flex items-center justify-center bg-black/40 p-4"
      @click.self="settingsOpen = false"
    >
      <div class="w-full max-w-md rounded-2xl bg-white p-6 shadow-xl dark:bg-neutral-800">
        <h3 class="mb-4 text-lg font-semibold">设置</h3>

        <div class="mb-4">
          <p class="mb-2 text-sm font-medium">图标样式</p>
          <div class="flex gap-2">
            <button
              v-for="opt in [
                { v: 'square', label: '方形图标' },
                { v: 'rect', label: '长方形卡片' }
              ]"
              :key="opt.v"
              class="rounded-full border px-4 py-1.5 text-sm"
              :class="
                iconStyle === opt.v
                  ? 'border-neutral-800 bg-neutral-800 text-white dark:border-neutral-200 dark:bg-neutral-200 dark:text-neutral-900'
                  : 'border-neutral-300 dark:border-neutral-600'
              "
              @click="saveIconStyle(opt.v)"
            >
              {{ opt.label }}
            </button>
          </div>
        </div>

        <div class="mb-4">
          <p class="mb-2 text-sm font-medium">主题</p>
          <div class="flex gap-2">
            <button
              v-for="opt in [
                { v: 'system', label: '跟随系统' },
                { v: 'light', label: '浅色' },
                { v: 'dark', label: '深色' }
              ]"
              :key="opt.v"
              class="rounded-full border px-4 py-1.5 text-sm"
              :class="
                serverTheme === opt.v
                  ? 'border-neutral-800 bg-neutral-800 text-white dark:border-neutral-200 dark:bg-neutral-200 dark:text-neutral-900'
                  : 'border-neutral-300 dark:border-neutral-600'
              "
              @click="saveServerTheme(opt.v)"
            >
              {{ opt.label }}
            </button>
          </div>
          <p class="mt-1 text-xs text-neutral-400">顶栏的主题按钮可临时切换本机显示，不影响服务器设置。</p>
        </div>

        <div class="mb-2">
          <p class="mb-2 text-sm font-medium">备份与恢复</p>
          <div class="flex flex-wrap gap-2">
            <button
              class="rounded-full border border-neutral-300 px-4 py-1.5 text-sm dark:border-neutral-600"
              @click="doExport"
            >
              导出备份
            </button>
            <label
              class="cursor-pointer rounded-full border border-neutral-300 px-4 py-1.5 text-sm dark:border-neutral-600"
            >
              导入备份
              <input type="file" accept="application/json,.json" class="hidden" @change="doImport" />
            </label>
          </div>
        </div>

        <p v-if="settingsMsg" class="mt-3 text-sm" :class="settingsMsgOk ? 'text-green-600' : 'text-red-500'">
          {{ settingsMsg }}
        </p>
        <div class="mt-5 flex justify-end">
          <button class="rounded-full px-4 py-2 text-sm" @click="settingsOpen = false">关闭</button>
        </div>
      </div>
    </div>

    <!-- 删除确认弹窗 -->
    <div
      v-if="confirmDialog.open"
      class="fixed inset-0 z-40 flex items-center justify-center bg-black/40 p-4"
      @click.self="confirmDialog.open = false"
    >
      <div class="w-full max-w-sm rounded-2xl bg-white p-6 shadow-xl dark:bg-neutral-800">
        <h3 class="mb-2 text-lg font-semibold">确认删除</h3>
        <p class="mb-5 text-sm text-neutral-500">{{ confirmDialog.message }}</p>
        <div class="flex justify-end gap-2">
          <button class="rounded-full px-4 py-2 text-sm" @click="confirmDialog.open = false">取消</button>
          <button
            class="rounded-full bg-red-500 px-5 py-2 text-sm text-white"
            @click="confirmDialog.onConfirm"
          >
            删除
          </button>
        </div>
      </div>
    </div>

    <!-- 提示条 -->
    <div
      v-if="toast"
      class="fixed bottom-6 left-1/2 z-50 -translate-x-1/2 rounded-full bg-neutral-800 px-5 py-2 text-sm text-white shadow-lg dark:bg-neutral-200 dark:text-neutral-900"
    >
      {{ toast }}
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { api, getToken, setToken } from './api.js'
import SiteIcon from './components/SiteIcon.vue'
import SiteCard from './components/SiteCard.vue'

// ---------- 数据 ----------
const groups = ref([])
const serverSettings = ref({ icon_style: 'square', theme: 'system' })
const auth = ref({ logged_in: false, username: null, needs_setup: false })
const loading = ref(true)
const loadError = ref('')
const query = ref('')

const needsSetup = computed(() => auth.value.needs_setup)

// ---------- 主题 ----------
// 本机覆盖（localStorage）优先于服务器设置；都未设置则跟随系统
const LOCAL_THEME_KEY = 'mynav_theme'
const localTheme = ref(localStorage.getItem(LOCAL_THEME_KEY) || '')
const serverTheme = computed(() => serverSettings.value.theme || 'system')
const effectiveTheme = computed(() => localTheme.value || serverTheme.value || 'system')

const themeMeta = {
  system: { label: '跟随系统', icon: '🌓' },
  light: { label: '浅色', icon: '☀️' },
  dark: { label: '深色', icon: '🌙' }
}
const themeLabel = computed(() => themeMeta[effectiveTheme.value]?.label || '跟随系统')
const themeIcon = computed(() => themeMeta[effectiveTheme.value]?.icon || '🌓')

function applyTheme() {
  const mode = effectiveTheme.value
  const dark =
    mode === 'dark' ||
    (mode === 'system' && window.matchMedia('(prefers-color-scheme: dark)').matches)
  document.documentElement.classList.toggle('dark', dark)
}

function cycleTheme() {
  const order = ['system', 'light', 'dark']
  const next = order[(order.indexOf(effectiveTheme.value) + 1) % order.length]
  localTheme.value = next
  localStorage.setItem(LOCAL_THEME_KEY, next)
  applyTheme()
}

window
  .matchMedia('(prefers-color-scheme: dark)')
  .addEventListener('change', applyTheme)

watch(effectiveTheme, applyTheme)

// ---------- 图标样式 ----------
const iconStyle = computed(() =>
  serverSettings.value.icon_style === 'rect' ? 'rect' : 'square'
)
const gridClass = computed(() =>
  iconStyle.value === 'rect'
    ? 'grid grid-cols-1 gap-3 sm:grid-cols-2'
    : 'grid grid-cols-3 gap-3 sm:grid-cols-4 md:grid-cols-6 lg:grid-cols-8'
)

// ---------- 搜索 ----------
const searchResults = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return []
  const out = []
  for (const g of groups.value) {
    for (const s of g.sites || []) {
      if (
        (s.title || '').toLowerCase().includes(q) ||
        (s.url || '').toLowerCase().includes(q) ||
        (s.description || '').toLowerCase().includes(q)
      ) {
        out.push({ ...s, _group: g.name })
      }
    }
  }
  return out
})

// ---------- 加载 ----------
async function loadAll() {
  loading.value = true
  loadError.value = ''
  try {
    const [pub, me] = await Promise.all([
      api.publicData(),
      getToken() ? api.me().catch(() => ({ logged_in: false, username: null })) : Promise.resolve({ logged_in: false, username: null })
    ])
    groups.value = pub.groups || []
    serverSettings.value = { icon_style: 'square', theme: 'system', ...(pub.settings || {}) }
    auth.value = {
      logged_in: !!me.logged_in,
      username: me.username || null,
      needs_setup: !!(me.needs_setup ?? pub.needs_setup)
    }
    applyTheme()
  } catch (e) {
    loadError.value = e.message || '加载失败，请检查后端服务'
  } finally {
    loading.value = false
  }
}

async function reloadPublic() {
  try {
    const pub = await api.publicData()
    groups.value = pub.groups || []
    serverSettings.value = { icon_style: 'square', theme: 'system', ...(pub.settings || {}) }
    auth.value.needs_setup = !!pub.needs_setup
    applyTheme()
  } catch (e) {
    showToast(e.message || '刷新失败')
  }
}

// ---------- 提示 ----------
const toast = ref('')
let toastTimer = null
function showToast(msg) {
  toast.value = msg
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => (toast.value = ''), 2500)
}

// ---------- 登录 / 首次设置 ----------
const loginOpen = ref(false)
const loginForm = reactive({ username: '', password: '', confirm: '' })
const authError = ref('')
const authBusy = ref(false)

async function doLogin() {
  authError.value = ''
  authBusy.value = true
  try {
    const res = await api.login(loginForm.username.trim(), loginForm.password)
    if (res.token) setToken(res.token)
    auth.value = { logged_in: true, username: res.username || loginForm.username.trim(), needs_setup: false }
    loginOpen.value = false
    loginForm.password = ''
    loginForm.confirm = ''
    await reloadPublic()
    showToast('登录成功')
  } catch (e) {
    authError.value = e.message || '登录失败'
  } finally {
    authBusy.value = false
  }
}

async function doSetup() {
  authError.value = ''
  if (loginForm.password.length < 4) {
    authError.value = '密码至少 4 位'
    return
  }
  if (loginForm.password !== loginForm.confirm) {
    authError.value = '两次输入的密码不一致'
    return
  }
  authBusy.value = true
  try {
    await api.setup(loginForm.username.trim(), loginForm.password)
    showToast('管理员已创建，请登录')
    auth.value.needs_setup = false
    await doLogin()
  } catch (e) {
    authError.value = e.message || '创建失败'
  } finally {
    authBusy.value = false
  }
}

async function doLogout() {
  try {
    await api.logout()
  } catch {
    // 忽略登出错误，本地照常退出
  }
  setToken(null)
  auth.value = { logged_in: false, username: null, needs_setup: auth.value.needs_setup }
  showToast('已退出登录')
  await reloadPublic()
}

// ---------- 分组 ----------
const groupDialog = reactive({ open: false, mode: 'add', id: null, name: '' })
const formError = ref('')

function openGroupDialog(mode, group) {
  formError.value = ''
  groupDialog.mode = mode
  groupDialog.id = group ? group.id : null
  groupDialog.name = group ? group.name : ''
  groupDialog.open = true
}

async function saveGroup() {
  formError.value = ''
  const name = groupDialog.name.trim()
  if (!name) {
    formError.value = '分组名称不能为空'
    return
  }
  try {
    if (groupDialog.mode === 'add') await api.createGroup(name)
    else await api.updateGroup(groupDialog.id, name)
    groupDialog.open = false
    await reloadPublic()
    showToast('已保存')
  } catch (e) {
    formError.value = e.message || '保存失败'
  }
}

const confirmDialog = reactive({ open: false, message: '', onConfirm: () => {} })

function askDeleteGroup(group) {
  confirmDialog.message = `确定删除分组“${group.name}”吗？该分组下的 ${group.sites.length} 个站点将一并删除。`
  confirmDialog.onConfirm = async () => {
    confirmDialog.open = false
    try {
      await api.deleteGroup(group.id)
      await reloadPublic()
      showToast('分组已删除')
    } catch (e) {
      showToast(e.message || '删除失败')
    }
  }
  confirmDialog.open = true
}

// ---------- 站点 ----------
const siteDialog = reactive({
  open: false,
  mode: 'add',
  id: null,
  group_id: null,
  title: '',
  url: '',
  description: '',
  icon: ''
})

function openSiteDialog(mode, site, groupId) {
  formError.value = ''
  siteDialog.mode = mode
  if (mode === 'add') {
    siteDialog.id = null
    siteDialog.group_id = groupId || (groups.value[0] && groups.value[0].id) || null
    siteDialog.title = ''
    siteDialog.url = ''
    siteDialog.description = ''
    siteDialog.icon = ''
  } else {
    siteDialog.id = site.id
    siteDialog.group_id =
      site.group_id || findGroupOfSite(site.id) || (groups.value[0] && groups.value[0].id)
    siteDialog.title = site.title || ''
    siteDialog.url = site.url || ''
    siteDialog.description = site.description || ''
    siteDialog.icon = site.icon || ''
  }
  siteDialog.open = true
}

function findGroupOfSite(siteId) {
  for (const g of groups.value) {
    if ((g.sites || []).some((s) => s.id === siteId)) return g.id
  }
  return null
}

function normalizeUrl(url) {
  const u = url.trim()
  if (!u) return u
  if (/^[a-zA-Z][a-zA-Z0-9+.-]*:\/\//.test(u)) return u
  return 'https://' + u
}

async function saveSite() {
  formError.value = ''
  const title = siteDialog.title.trim()
  const url = normalizeUrl(siteDialog.url)
  if (!title) {
    formError.value = '标题不能为空'
    return
  }
  if (!url) {
    formError.value = '网址不能为空'
    return
  }
  const payload = {
    group_id: siteDialog.group_id,
    title,
    url,
    description: siteDialog.description.trim(),
    icon: siteDialog.icon.trim()
  }
  try {
    if (siteDialog.mode === 'add') await api.createSite(payload)
    else await api.updateSite(siteDialog.id, payload)
    siteDialog.open = false
    await reloadPublic()
    showToast('已保存')
  } catch (e) {
    formError.value = e.message || '保存失败'
  }
}

function askDeleteSite(site) {
  confirmDialog.message = `确定删除站点“${site.title}”吗？`
  confirmDialog.onConfirm = async () => {
    confirmDialog.open = false
    try {
      await api.deleteSite(site.id)
      await reloadPublic()
      showToast('站点已删除')
    } catch (e) {
      showToast(e.message || '删除失败')
    }
  }
  confirmDialog.open = true
}

// ---------- 拖拽排序 ----------
// 站点拖拽
const dragSite = ref(null) // { siteId, fromGroupId }
const dropSiteId = ref(null)
const dropGroupId = ref(null)
// 分组拖拽
const dragGroupId = ref(null)

function onSiteDragStart(e, site, groupId) {
  if (!auth.value.logged_in) return
  dragSite.value = { siteId: site.id, fromGroupId: groupId }
  e.dataTransfer.effectAllowed = 'move'
  try {
    e.dataTransfer.setData('text/plain', String(site.id))
  } catch {}
}

function onSiteDragOver(e, site, groupId) {
  if (!dragSite.value) return
  e.preventDefault()
  dropSiteId.value = site.id
  dropGroupId.value = groupId
}

function onGroupDragOver(e, group) {
  if (!dragSite.value) return
  e.preventDefault()
  dropGroupId.value = group.id
  dropSiteId.value = null
}

async function onSiteDrop(e, targetSite, targetGroupId) {
  e.preventDefault()
  const dragged = dragSite.value
  clearDrag()
  if (!dragged || dragged.siteId === targetSite.id) return
  await moveSite(dragged.siteId, dragged.fromGroupId, targetGroupId, targetSite.id)
}

async function onGroupDrop(e, group) {
  e.preventDefault()
  const dragged = dragSite.value
  // 站点拖到分组空白处：追加到该分组末尾
  if (dragged) {
    clearDrag()
    if (dragged.fromGroupId === group.id) return
    await moveSite(dragged.siteId, dragged.fromGroupId, group.id, null)
    return
  }
  // 分组拖拽：把被拖分组移到目标分组之前
  if (dragGroupId.value && dragGroupId.value !== group.id) {
    const ids = groups.value.map((g) => g.id)
    const from = ids.indexOf(dragGroupId.value)
    const to = ids.indexOf(group.id)
    ids.splice(from, 1)
    ids.splice(to, 0, dragGroupId.value)
    const movedId = dragGroupId.value
    dragGroupId.value = null
    try {
      await api.orderGroups(ids)
      await reloadPublic()
      showToast('分组顺序已保存')
    } catch (err) {
      showToast(err.message || '保存分组顺序失败')
      await reloadPublic()
    }
    void movedId
  }
}

async function moveSite(siteId, fromGroupId, toGroupId, beforeSiteId) {
  // 先本地重排，再持久化受影响分组的顺序
  const fromGroup = groups.value.find((g) => g.id === fromGroupId)
  const toGroup = groups.value.find((g) => g.id === toGroupId)
  if (!fromGroup || !toGroup) return
  const idx = fromGroup.sites.findIndex((s) => s.id === siteId)
  if (idx === -1) return
  const [moved] = fromGroup.sites.splice(idx, 1)
  if (beforeSiteId) {
    const at = toGroup.sites.findIndex((s) => s.id === beforeSiteId)
    toGroup.sites.splice(at === -1 ? toGroup.sites.length : at, 0, moved)
  } else {
    toGroup.sites.push(moved)
  }
  try {
    // 跨分组移动时，后端以站点所属分组为准保存顺序；先更新站点分组，再保存目标分组顺序
    if (fromGroupId !== toGroupId) {
      await api.updateSite(siteId, {
        group_id: toGroupId,
        title: moved.title,
        url: moved.url,
        description: moved.description || '',
        icon: moved.icon || ''
      })
    }
    await api.orderSites(toGroupId, toGroup.sites.map((s) => s.id))
    if (fromGroupId !== toGroupId) {
      await api.orderSites(fromGroupId, fromGroup.sites.map((s) => s.id))
    }
    await reloadPublic()
    showToast('顺序已保存')
  } catch (err) {
    showToast(err.message || '保存顺序失败')
    await reloadPublic()
  }
}

function onGroupDragStart(e, group) {
  if (!auth.value.logged_in) return
  dragGroupId.value = group.id
  e.dataTransfer.effectAllowed = 'move'
  try {
    e.dataTransfer.setData('text/plain', 'group:' + group.id)
  } catch {}
}

function clearDrag() {
  dragSite.value = null
  dropSiteId.value = null
  dropGroupId.value = null
}

// ---------- 设置 ----------
const settingsOpen = ref(false)
const settingsMsg = ref('')
const settingsMsgOk = ref(true)

async function saveIconStyle(style) {
  try {
    await api.updateSettings({ icon_style: style })
    serverSettings.value.icon_style = style
    settingsMsg.value = '图标样式已保存'
    settingsMsgOk.value = true
    await reloadPublic()
  } catch (e) {
    settingsMsg.value = e.message || '保存失败'
    settingsMsgOk.value = false
  }
}

async function saveServerTheme(theme) {
  try {
    await api.updateSettings({ theme })
    serverSettings.value.theme = theme
    // 服务器主题变更后，清除本机临时覆盖，让服务器设置生效
    localTheme.value = ''
    localStorage.removeItem(LOCAL_THEME_KEY)
    applyTheme()
    settingsMsg.value = '主题已保存'
    settingsMsgOk.value = true
    await reloadPublic()
  } catch (e) {
    settingsMsg.value = e.message || '保存失败'
    settingsMsgOk.value = false
  }
}

async function doExport() {
  try {
    const blob = await api.exportBackup()
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = 'mynav-backup.json'
    document.body.appendChild(a)
    a.click()
    a.remove()
    URL.revokeObjectURL(url)
    settingsMsg.value = '备份已下载'
    settingsMsgOk.value = true
  } catch (e) {
    settingsMsg.value = e.message || '导出失败'
    settingsMsgOk.value = false
  }
}

async function doImport(e) {
  const file = e.target.files && e.target.files[0]
  e.target.value = ''
  if (!file) return
  try {
    const text = await file.text()
    const data = JSON.parse(text)
    await api.importBackup(data)
    settingsMsg.value = '导入成功'
    settingsMsgOk.value = true
    await reloadPublic()
  } catch (err) {
    settingsMsg.value = err.message || '导入失败，请检查文件格式'
    settingsMsgOk.value = false
  }
}

onMounted(loadAll)
</script>
