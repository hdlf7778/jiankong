import OSS from 'ali-oss'

// 配置信息，这里的配置需要替换为你自己的真实配置
const client = (authetication) => {
  new OSS({
    region: 'oss-cn-beijing',
    accessKeyId: authetication.accessKeyId || authetication.AccessKeyId,
    accessKeySecret: authetication.accessKeySecret || authetication.AccessKeySecret,
    stsToken: authetication.securityToken || authetication.SecurityToken,
    endpoint: authetication.endpoint,
    expireTime: authetication.expiration || authetication.Expiration,
    bucket: 's-eoffcn-com',
    cdnDomain: authetication.cdnDomain,
  })
}

export default client
