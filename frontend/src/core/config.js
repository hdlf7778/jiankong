/**
 * 网站配置文件
 */

const config = {
  appName: '中公教育采集系统',
  appLogo: 'https://www.gin-vue-admin.com/img/logo.png',
  showViteLogo: true
}

export const viteLogo = (env) => {
  if (config.showViteLogo) {
    const chalk = require('chalk')
    console.log('\n', chalk.green("欢迎使用中公教育采集系统！"))
  }
}

export default config
