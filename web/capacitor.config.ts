import type { CapacitorConfig } from '@capacitor/cli'

const config: CapacitorConfig = {
  appId: 'com.eastsirius.arsenal',
  appName: '炼金术士的军火库',
  webDir: 'dist-app',
  server: {
    androidScheme: 'https',
  },
  android: {
    allowMixedContent: true,
    backgroundColor: '#F6F1E7',
  },
  plugins: {
    CapacitorHttp: {
      enabled: true,
    },
  },
}

export default config
