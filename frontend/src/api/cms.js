import service from '@/utils/requestCms'

export const checkData = (data) => {
    return service({
        url: '/checkContent',
        method: 'post',
        data
    })
}