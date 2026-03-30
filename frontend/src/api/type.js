import service from '@/utils/request'

export const getType = () => {
    return service({
        url: '/type/getType',
        method: 'get'
    })
}

export const addType = (data) => {
    return service({
        url: '/type/addType',
        method: 'post',
        data
    })
}

export const delType = (data) => {
    return service({
        url: '/type/delType?id='+data,
        method: 'get'
    })
}
