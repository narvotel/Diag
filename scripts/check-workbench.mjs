import { fileURLToPath } from 'node:url'
import { resolve } from 'node:path'
import { build, normalizePath } from 'vite'
import vue from '@vitejs/plugin-vue'

// 不加载产品 Vite 配置，防止别名或自动注入掩盖对项目代码的引用。
const root = fileURLToPath(new URL('../src/workbench/', import.meta.url))
const prefix = normalizePath(root)
await build({
  root,
  configFile: false,
  publicDir: false,
  logLevel: 'error',
  plugins: [
    vue(),
    {
      name: 'workbench-boundary',
      generateBundle() {
        for (const id of this.getModuleIds()) {
          if (id !== 'vue' && id !== '\0plugin-vue:export-helper' && !id.startsWith(prefix)) {
            this.error('工作台组件引用了外部模块 ' + id)
          }
        }
      },
    },
  ],
  build: {
    write: false,
    lib: { entry: resolve(root, 'index.ts'), formats: ['es'], fileName: 'workbench' },
    rollupOptions: { external: ['vue'] },
  },
})
console.log('工作台组件独立构建通过，运行时仅依赖 Vue')
