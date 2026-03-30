export const randomPass = () => {
    var letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ";
    var numbers = "0123456789";
    var specials = "@$!%*?&";
    var chars = letters + numbers + specials
    
    var password = "";

    // 生成至少一个字母
    var randomLetterIndex = Math.floor(Math.random() * letters.length);
    password += letters.charAt(randomLetterIndex);
    
    // 生成至少一个数字
    var randomNumberIndex = Math.floor(Math.random() * numbers.length);
    password += numbers.charAt(randomNumberIndex);
    
    // 生成至少一个特殊字符
    var randomSpecialIndex = Math.floor(Math.random() * specials.length);
    password += specials.charAt(randomSpecialIndex);

    chars = shuffleString(chars)
    for (var i = 0; i < 5; i++) {
        var randomIndex = Math.floor(Math.random() * chars.length);
        password += chars.charAt(randomIndex);
    }
    
    return shuffleString(password);
}

export const shuffleString = (str) => {
    var shuffledString = str.split(''); // 将字符串转换为字符数组
    
    // Fisher-Yates 洗牌算法
    for (var i = shuffledString.length - 1; i > 0; i--) {
        var j = Math.floor(Math.random() * (i + 1));
        var temp = shuffledString[i];
        shuffledString[i] = shuffledString[j];
        shuffledString[j] = temp;
    }
    
    return shuffledString.join(''); // 将字符数组转换回字符串
}

export const checkPass = (str) => {
    var regex = /^(?=.*[a-zA-Z])(?=.*\d)(?=.*[@$!%*?&])[A-Za-z\d@$!%*?&]+$/;
    if (!regex.test(str)) {
        return false
    }
    return true
}