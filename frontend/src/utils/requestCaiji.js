import axios from 'axios' // 引入axios
import { ElMessage, ElMessageBox } from 'element-plus'

const service = axios.create({
    baseURL: import.meta.env.VITE_CAIJI_API,
    timeout: 99999
  })

service.interceptors.request.use(
config => {
    config.headers = {
    'Content-Type': 'application/json',
    ...config.headers
    }
    return config
},
error => {
    ElMessage({
    showClose: true,
    message: error,
    type: 'error'
    })
    return error
}
)

service.interceptors.response.use(
    response => {
      if (response.data.code === 0) {
        return response.data
      } else {
        ElMessage({
          showClose: true,
          message: response.data.msg || decodeURI(response.headers.msg),
          type: 'error'
        })
        return response.data.msg ? response.data : response
      }
    },
    error => {
      if (!error.response) {
        ElMessageBox.confirm(`
          <p>检测到请求错误</p>
          <p>${error}</p>
          `, '请求报错', {
          dangerouslyUseHTMLString: true,
          distinguishCancelAndClose: true,
          confirmButtonText: '稍后重试',
          cancelButtonText: '取消'
        })
        return
      }
  
      switch (error.response.status) {
        case 500:
          ElMessageBox.confirm(`
          <p>检测到接口错误${error}</p>
          <p>错误码<span style="color:red"> 500 </span>：此类错误内容常见于后台错误！</p>
          `, '接口报错', {
            dangerouslyUseHTMLString: true,
            distinguishCancelAndClose: true,
            confirmButtonText: '清理缓存',
            cancelButtonText: '取消'
          })
          break
        case 404:
          ElMessageBox.confirm(`
            <p>检测到接口错误${error}</p>
            <p>错误码<span style="color:red"> 404 </span>：此类错误多为接口未注册（或未重启）或者请求路径（方法）与api路径（方法）不符--如果为自动化代码请检查是否存在空格</p>
            `, '接口报错', {
            dangerouslyUseHTMLString: true,
            distinguishCancelAndClose: true,
            confirmButtonText: '我知道了',
            cancelButtonText: '取消'
          })
          break
      }
  
      return error
    }
  )

export default service