好，那我给你一个**一步到位、稳定不出坑的方案（任务计划 + 静默运行 + 延迟启动 + 管理员权限）**，适合你这个程序长期自启。

---

# ✅ 第一步：先准备好 BAT（用这个最终版）

@echo off
cd /d D:\IsoGuard

start "" /b main.exe --config D:\IsoGuard\configs\client.conf

exit
---

# ✅ 第二步：用 **Windows Task Scheduler 配置开机自启**

### 1️⃣ 打开任务计划程序

```
Win + R → taskschd.msc
```

---

### 2️⃣ 创建任务（不是“基本任务”）

点击：

```
创建任务
```

---

### 3️⃣【常规】

* 名称：`IsoGuard`
* ✅ 勾选：**使用最高权限运行**
* 配置：选 Windows 10 / 11

---

### 4️⃣【触发器】

点击“新建”：

* 开始任务：👉 **启动时**
* ✅ 勾选：**延迟任务 30 秒**

👉 很关键，避免系统刚开机资源没准备好

---

### 5️⃣【操作】

点击“新建”：

* 程序或脚本：

  ```
  cmd.exe
  ```
* 添加参数：

  ```
  /c D:\workspace\IsoGuard\start_isoguard.bat
  ```

---

### 6️⃣【条件】（建议改）

* ❌ 取消：

  ```
  只有在使用交流电源时才启动
  ```

---

### 7️⃣【设置】

* ✅ 允许按需运行
* ✅ 如果失败，重新启动（可选）

---

# 🎯 最终效果

开机后：

* 自动运行 ✅
* 延迟 30 秒 ✅
* 后台静默运行 ✅
* 管理员权限 ✅

---

# 🧪 测试一下（很重要）

在任务计划程序里：

👉 右键任务 → **运行**

看是否：

* 程序正常启动
* 没有弹窗报错

---

### 问题RDP 连接问题
```powershell
# 1. 测试 Client B 到服务器的直接连通性（定位丢包在哪一跳）
ping 10.10.1.1 -n 20
# 2. 关闭 NLA（减少握手步骤）
Set-ItemProperty -Path "HKLM:\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp" -Name "UserAuthentication" -Value 0

# 3. 使用 RDP 安全层代替 TLS（绕过 TLS 握手）
Set-ItemProperty -Path "HKLM:\SYSTEM\CurrentControlSet\Control\Terminal Server\WinStations\RDP-Tcp" -Name "SecurityLayer" -Value 0

# 4. 重启 RDP 服务使设置生效
Restart-Service TermService -Force
```