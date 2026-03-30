import service from '@/utils/request'

export const hide = (data) => {
    return service({
        url: '/cat/hide?id='+data,
        method: 'get'
    })
}

export const getCatData = () => {
    return service({
        url: '/cat/getCatTree',
        method: 'get'
    })
}

export const getCatList = (pid) => {
    return service({
        url: '/cat/getCatList?pid='+pid,
        method: 'get'
    })
}

export const getCatExist = (data) => {
    return service({
        url : '/cat/getCatExist?id='+data.id+'&name='+data.name,
        method: 'get'
    })
}

export const saveCat = (data) => {
    return service({
        url : '/cat/saveCat',
        method: 'post',
        data
    })
}

export const deleteCat = (data) => {
    return service({
        url : '/cat/deleteCat?id='+data,
        method: 'get'
    })
}

export const getParentCat = (data) => {
    return service({
        url : '/cat/getParentCat?catid='+data,
        method: 'get'
    })
}