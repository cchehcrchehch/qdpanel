<template>
  <div class="portal">
    <div class="portal-card">
      <div class="brand">
        <div class="logo">Q</div>
        <div>
          <strong>QdPanel</strong>
          <span>子账户门户</span>
        </div>
      </div>

      <el-tabs v-model="tab" stretch>
        <el-tab-pane label="登录" name="login">
          <el-form @submit.prevent="login">
            <el-form-item>
              <el-input v-model="loginForm.username" size="large" placeholder="用户名" :prefix-icon="User" />
            </el-form-item>
            <el-form-item>
              <el-input
                v-model="loginForm.password"
                size="large"
                type="password"
                show-password
                placeholder="密码"
                :prefix-icon="Lock"
                @keyup.enter="login"
              />
            </el-form-item>
            <el-button type="primary" size="large" class="submit" :loading="loading" @click="login">登录</el-button>
          </el-form>
        </el-tab-pane>

        <el-tab-pane label="注册" name="register">
          <el-form @submit.prevent="register">
            <el-form-item>
              <el-input v-model="regForm.username" size="large" placeholder="用户名（3-32 位）" :prefix-icon="User" />
            </el-form-item>
            <el-form-item>
              <el-input v-model="regForm.password" size="large" type="password" show-password placeholder="密码（至少 6 位）" :prefix-icon="Lock" />
            </el-form-item>
            <el-form-item>
              <el-input v-model="regForm.confirm" size="large" type="password" show-password placeholder="确认密码" :prefix-icon="Lock" />
            </el-form-item>
            <el-form-item>
              <el-input v-model="regForm.note" size="large" placeholder="备注（可选）" />
            </el-form-item>
            <el-button type="primary" size="large" class="submit" :loading="registering" @click="register">注册子账户</el-button>
            <p class="hint">注册后默认为只读角色，如需运维权限请联系管理员调整。</p>
          </el-form>
        </el-tab-pane>
      </el-tabs>

      <div class="foot">
        <span>管理员请通过安全入口访问管理面板</span>
      </div>
    </div>

    <el-dialog v-model="keyDialog" title="注册成功" width="min(480px, 92vw)">
      <p class="key-tip">子账户 <b>{{ registeredUser }}</b> 已创建，请保存认证密钥，用于在子面板注册时填写：</p>
      <div class="key-box qd-mono">{{ registeredKey }}</div>
      <p class="key-hint">密钥永久有效，请勿泄露；丢失后可在主面板「云服务管理 → 认证密钥」重新生成。</p>
      <template #footer>
        <el-button type="primary" @click="keyDialog = false">我已保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Lock, User } from '@element-plus/icons-vue'
import { api } from '@/api'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const auth = useAuthStore()
const tab = ref('login')
const keyDialog = ref(false)
const registeredKey = ref('')
const registeredUser = ref('')
const loading = ref(false)
const registering = ref(false)
const loginForm = reactive({ username: '', password: '' })
const regForm = reactive({ username: '', password: '', confirm: '', note: '' })

async function login() {
  if (!loginForm.username || !loginForm.password) {
    ElMessage.warning('请输入用户名与密码')
    return
  }
  loading.value = true
  try {
    await auth.login(loginForm.username, loginForm.password)
    await router.push('/portal')
  } catch {
  } finally {
    loading.value = false
  }
}

async function register() {
  if (regForm.username.trim().length < 3) {
    ElMessage.warning('用户名至少 3 位')
    return
  }
  if (regForm.password.length < 6) {
    ElMessage.warning('密码至少 6 位')
    return
  }
  if (regForm.password !== regForm.confirm) {
    ElMessage.warning('两次输入的密码不一致')
    return
  }
  registering.value = true
  try {
    const res = await api.portalRegister({ username: regForm.username.trim(), password: regForm.password, note: regForm.note })
    if (res && res.pair_key) {
      registeredKey.value = res.pair_key
      registeredUser.value = res.username
      keyDialog.value = true
      tab.value = 'login'
      loginForm.username = res.username
      loginForm.password = ''
    } else {
      ElMessage.success('注册成功，请登录')
      tab.value = 'login'
      loginForm.username = regForm.username.trim()
      loginForm.password = ''
    }
  } catch {
  } finally {
    registering.value = false
  }
}
</script>

<style scoped lang="scss">
.portal {
  min-height: 100%;
  display: grid;
  place-items: center;
  padding: 24px;
  background:
    radial-gradient(900px 500px at 15% 0%, rgba(59, 130, 246, 0.16), transparent 60%),
    radial-gradient(700px 400px at 85% 100%, rgba(34, 211, 238, 0.12), transparent 60%),
    var(--qd-bg);
}

.portal-card {
  width: 100%;
  max-width: 420px;
  background: var(--qd-card-bg);
  border: 1px solid var(--qd-border);
  border-radius: 16px;
  padding: 26px 24px 18px;
  box-shadow: 0 20px 60px rgba(16, 24, 40, 0.12);
}

.brand {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 18px;

  .logo {
    width: 40px;
    height: 40px;
    border-radius: 12px;
    display: grid;
    place-items: center;
    font-weight: 700;
    color: #fff;
    background: linear-gradient(135deg, #3b82f6, #22d3ee);
  }

  strong {
    display: block;
    font-size: 16px;
  }

  span {
    font-size: 12px;
    color: var(--qd-text-mute);
  }
}

.submit {
  width: 100%;
  margin-top: 4px;
}

.hint {
  margin: 12px 0 0;
  font-size: 12px;
  color: var(--qd-text-mute);
  line-height: 1.6;
}

.foot {
  margin-top: 16px;
  padding-top: 14px;
  border-top: 1px solid var(--qd-border);
  text-align: center;
  font-size: 12px;
  color: var(--qd-text-mute);
}

.key-tip {
  margin: 0 0 12px;
  font-size: 13px;
  line-height: 1.7;
}

.key-box {
  padding: 12px 14px;
  border-radius: 10px;
  border: 1px solid var(--qd-border);
  background: var(--qd-card-hover);
  font-size: 15px;
  font-weight: 600;
  color: var(--qd-primary);
  letter-spacing: 0.5px;
  word-break: break-all;
}

.key-hint {
  margin: 10px 0 0;
  font-size: 12px;
  color: var(--qd-text-mute);
  line-height: 1.7;
}
</style>
