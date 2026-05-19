package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"io/ioutil"
	"bufio"
)

const (
	delay         = 2
	monitoramento = 2
	sitesFile     = "sites.txt"
)

func main() {
	exibeIntroducao()

	for {
		exibeMenu()

		command := leComando()

		switch command {
		case 1:
			iniciarMonitoramento()
		case 2:
			lerLogs()
		case 0:
			fmt.Println("Saindo do programa...")
			os.Exit(0)
		default:
			fmt.Println("Não conheço esse comando")
			os.Exit(-1)
		}
	}
}

func exibeIntroducao() {
	memberName := "kleydson"
	version := 1.1

	fmt.Println("Olá, sr(a).", memberName)
	fmt.Println("Este programa está na versão", version)
	fmt.Println()
	// fmt.Println("its the type of ", reflect.TypeOf(version))
}

func exibeMenu() {
	fmt.Println("1- Iniciar Monitoramento")
	fmt.Println("2- Exibir Logs")
	fmt.Println("0- Sair do Programa")
	fmt.Print("Escolha um comando: ")
}

func leComando() int {
	// var command int
	// fmt.Scanf("%d", &command)

	command := 0
	fmt.Scan(&command)
	fmt.Println("O comando escolhido foi:", command)

	return command
}

func iniciarMonitoramento() {
	fmt.Println("\nMonitorando...")
	sites := leSitesArquivo()
	for i := 0; i < monitoramento; i++ {
		for index, site := range sites {
			fmt.Println("Testando site", index, ":", site)
			testaSite(site, index)
		}
		fmt.Println()
		time.Sleep(delay * time.Second)
	}
}

func leSitesArquivo() []string {
	return lerArquivo(sitesFile)
}

func lerArquivo(file string) []string {
	var linhas []string

	arquivo, err := os.Open(file)
	// arquivo, err := ioutil.ReadFile(sitesFile)
	if err != nil {
		fmt.Println("ocorreu o seguinte erro ao abrir o arquivo", err.Error())
	}
	// fmt.Println(string(arquivo))

	leitor := bufio.NewReader(arquivo)
	for {
		linha, err := leitor.ReadString('\n')
		linha = strings.TrimSpace(linha)
		if err == io.EOF {
			break
		} else if err != nil {
			fmt.Println("ocorreu um erro ao ler a linha", err.Error())
		}
		linhas = append(linhas, linha)
	}
	arquivo.Close()

	return linhas
}

func testaSite(site string, index int) {
	res, err := http.Get(site)

	if err != nil {
		fmt.Println("Ocorreu um erro ao fazer a requisição", err.Error())
	} else {

		if res.StatusCode == 200 {
			fmt.Println("site", index, "tudo certo", res.StatusCode)
		} else {
			fmt.Println("site", index, "ocorreu um erro", res.StatusCode)
		}
		registrarLog(site, res.StatusCode)
	}

	fmt.Println()
}

func logFileName() string {
	var logFile string

	today := time.Now().Format("2006_01_02")

	logFile = fmt.Sprintf("logs/log_%s.log", today)

	return logFile
}

func registrarLog(site string, statusCode int) {
	arquivo, err := os.OpenFile(logFileName(), os.O_RDWR|os.O_APPEND|os.O_CREATE, 0666)
	if err != nil {
		fmt.Println("aconteceu um erro", err.Error())
	}

	data := time.Now().Format("2006-01-02 15:04:05")
	linha := fmt.Sprintf("[%s - site: %s | statusCode: %d]\n", data, site, statusCode)
	arquivo.WriteString(linha)

	arquivo.Close()
}

func lerLogs() {
	fmt.Println("Exibindo logs...")
	arquivo, err := ioutil.ReadFile(sitesFile)
	if err != nil {
		fmt.Println("ocorreu o seguinte erro ao abrir o arquivo", err.Error())
	}
	fmt.Println(string(arquivo))
}
