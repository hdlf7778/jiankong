package ftputil

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"www.offcn.com/caiji/global"
)

type FTPClient struct {
	conn   net.Conn
	reader *textproto.Reader
}

func NewFTPClient(host string, port int) (*FTPClient, error) {
	// 连接到 FTP 服务器
	conn, err := net.Dial("tcp", fmt.Sprintf("%s:%d", host, port))
	if err != nil {
		return nil, err
	}

	ftpClient := &FTPClient{
		conn:   conn,
		reader: textproto.NewReader(bufio.NewReader(conn)),
	}

	message, _ := ftpClient.reader.ReadLine()
	global.GVA_LOG.Info("ftp欢迎消息... " + message)

	return ftpClient, nil
}

// Login 登录到 FTP 服务器
func (f *FTPClient) Login(username, password string) error {
	_, _ = f.reader.ReadLine() // 读取用户名提示
	_, err := fmt.Fprintln(f.conn, "USER "+username)
	fmt.Println(err)
	_, _ = f.reader.ReadLine() // 读取密码提示
	_, err = fmt.Fprintln(f.conn, "PASS "+password)
	fmt.Println(22, err)
	return nil
}

// UploadFile 上传文件
func (f *FTPClient) UploadFile(remote, filename string) error {
	fmt.Println(remote, filename)
	// 检查并创建目录
	dir := filepath.Dir(remote)
	if err := f.createRemoteDirectory(dir); err != nil {
		return err
	}

	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = fmt.Fprintln(f.conn, "STOR "+remote)
	fmt.Println(555, err)

	_, err = f.reader.ReadLine() // 读取文件上传响应
	fmt.Println(666, err)
	writer := bufio.NewWriter(f.conn)
	_, err = io.Copy(writer, file)
	if err != nil {
		return err
	}
	err = writer.Flush()
	if err != nil {
		return err
	}

	_, _ = f.reader.ReadLine() // 读取上传完成响应

	return nil
}

// createRemoteDirectory 创建远程目录
func (f *FTPClient) createRemoteDirectory(dir string) error {
	fmt.Println(dir)
	// 检查目录是否存在
	_, err := fmt.Fprintln(f.conn, "CWD "+dir)
	fmt.Println(33, err)
	_, _ = f.reader.ReadLine() // 读取更改目录响应

	// 如果目录不存在，则创建目录
	if strings.HasPrefix(dir, "/") {
		_, err = fmt.Fprintln(f.conn, "MKD "+dir)
	} else {
		_, err = fmt.Fprintln(f.conn, "MKD ./"+dir)
	}
	fmt.Println(44, err)
	_, _ = f.reader.ReadLine() // 读取创建目录响应
	return nil
}
