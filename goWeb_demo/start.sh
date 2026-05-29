#!/bin/bash

# 设置终端输出颜色
GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m' # 恢复默认颜色

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}    🚀 正在启动极简用户中心服务...    ${NC}"
echo -e "${BLUE}========================================${NC}"

# 1. 检查必要文件是否存在
if [ ! -f "docker-compose.yml" ]; then
    echo -e "${RED}❌ 错误: 当前目录下未找到 docker-compose.yml 文件！${NC}"
    echo -e "请确保你在项目的根目录下运行此脚本。"
    exit 1
fi

# 2. 停止并清理可能存在的旧容器
echo -e "\n${BLUE}🛑 正在清理旧容器环境...${NC}"
docker compose down

# 3. 启动新容器（后台运行）
echo -e "\n${BLUE}⏳ 正在拉起 Go 环境与服务...${NC}"
# 注意：这里使用的是新版 Docker Compose V2 的命令格式。如果你使用的是很老的版本，可能需要改为 docker-compose up -d
docker compose up -d

# 4. 检查启动结果并输出指引
if [ $? -eq 0 ]; then
    echo -e "\n${GREEN}✅ 服务启动成功！环境已在后台稳定运行。${NC}"
    echo -e "----------------------------------------"
    echo -e "🌐 前端演示地址: ${GREEN}http://localhost:8080${NC}"
    echo -e "📜 查看实时日志: ${BLUE}docker compose logs -f${NC}"
    echo -e "🛑 停止运行服务: ${BLUE}docker compose down${NC}"
    echo -e "----------------------------------------\n"
else
    echo -e "\n${RED}❌ 服务启动失败！${NC}"
    echo -e "请检查你的 Docker 引擎是否已启动，或者查看上方报错信息。"
fi