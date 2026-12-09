<template>
  <div class="login-page">
    <div class="side">
      <div class="brand">
        <svg viewBox="0 0 32 32" width="40" height="40">
          <defs>
            <linearGradient id="lg" x1="0" y1="0" x2="1" y2="1">
              <stop offset="0" stop-color="#3b82f6" />
              <stop offset="1" stop-color="#22d3ee" />
            </linearGradient>
          </defs>
          <rect width="32" height="32" rx="9" fill="url(#lg)" />
          <path d="M10 21V11h6.5a5 5 0 0 1 0 10H13" stroke="#fff" stroke-width="2.4" fill="none" stroke-linecap="round" />
          <path d="M14 24l4 4" stroke="#fff" stroke-width="2.4" stroke-linecap="round" />
        </svg>
        <div>
          <h1>QdPanel</h1>
          <span>Linux 服务器管理面板</span>
        </div>
      </div>
      <div class="features">
        <div class="feature">
          <strong>一体化运维</strong>
          <span>容器、虚拟机、LXC 与网络设施统一管理</span>
        </div>
        <div class="feature">
          <strong>按需选装</strong>
          <span>Docker、KVM、组网组件不预装，能力探测后才出现</span>
        </div>
        <div class="feature">
          <strong>多节点编排</strong>
          <span>本地与异地服务器统一纳管，支持 MeshLink / EasyTier</span>
        </div>
      </div>
      <div class="foot">QdPanel · Open Source Server Panel</div>
    </div>

    <div class="form-wrap">
      <div class="form-card">
        <h2>登录面板</h2>
        <p class="hint">请输入管理员账户与密码</p>
        <el-form :model="form" @submit.prevent="submit">
          <el-form-item>
            <el-input v-model="form.username" size="large" placeholder="用户名" :prefix-icon="User" autocomplete="username" />
          </el-form-item>
          <el-form-item>
            <el-input
              v-model="form.password"
              size="large"
              type="password"
              placeholder="密码"
              show-password
              :prefix-icon="Lock"
              autocomplete="current-password"
              @keyup.enter="submit"
            />
          </el-form-item>
          <el-button type="primary" size="large" class="submit" :loading="loading" @click="submit">
            进入面板
          </el-button>
        </el-form>
        <div class="tips">
          <span>首次安装默认账户 admin / password，登录后请立即修改</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Lock, User } from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const router = useRouter()
const route = useRoute()
const loading = ref(false)
const form = reactive({ username: 'admin', password: '' })

async function submit() {
  if (!form.username || !form.password) {
    ElMessage.warning('请输入用户名和密码')
    return
  }
  loading.value = true
  try {
    await auth.login(form.username, form.password)
    const redirect = (route.query.redirect as string) || '/overview'
    router.push(redirect)
  } catch {
  } finally {
    loading.value = false
  }
}
</script>

<style scoped lang="scss">
.login-page {
  display: flex;
  height: 100%;
  background: var(--qd-bg);
}

.side {
  flex: 1.1;
  padding: 56px 60px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  background:
    radial-gradient(700px 500px at 10% 10%, rgba(59, 130, 246, 0.25), transparent 60%),
    radial-gradient(600px 500px at 90% 90%, rgba(34, 211, 238, 0.15), transparent 60%),
    linear-gradient(160deg, #0d1420 0%, #0a0e16 100%);
  border-right: 1px solid var(--qd-border);
}

.brand {
  display: flex;
  align-items: center;
  gap: 14px;

  h1 {
    margin: 0;
    font-size: 24px;
    letter-spacing: 0.5px;
  }

  span {
    color: var(--qd-text-dim);
    font-size: 13px;
  }
}

.features {
  display: flex;
  flex-direction: column;
  gap: 22px;
  max-width: 440px;

  .feature {
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding-left: 16px;
    border-left: 2px solid rgba(59, 130, 246, 0.5);

    strong {
      font-size: 15px;
    }

    span {
      color: var(--qd-text-dim);
      font-size: 13px;
      line-height: 1.6;
    }
  }
}

.foot {
  color: var(--qd-text-mute);
  font-size: 12px;
}

.form-wrap {
  flex: 1;
  display: grid;
  place-items: center;
  padding: 40px;
}

.form-card {
  width: 100%;
  max-width: 360px;

  h2 {
    margin: 0 0 6px;
    font-size: 22px;
  }

  .hint {
    margin: 0 0 26px;
    color: var(--qd-text-dim);
    font-size: 13px;
  }
}

.submit {
  width: 100%;
  margin-top: 6px;
  height: 44px;
  font-size: 15px;
  letter-spacing: 1px;
}

.tips {
  margin-top: 18px;
  font-size: 12px;
  color: var(--qd-text-mute);
  text-align: center;
}

@media (max-width: 860px) {
  .side {
    display: none;
  }
}
</style>
