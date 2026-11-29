# OpenList 跨平台共享库构建

> 将 [OpenList](https://github.com/OpenListTeam/OpenList) 编译为可被 C / C++ / C# / Java / Flutter / Rust 等任意语言调用的**动态链接库**（Windows DLL + Android SO），通过一个自定义的 `c_export.go` 文件导出 Go 函数，并由 GitHub Actions 自动完成跨平台交叉编译。

---

## 📖 项目简介

[OpenList](https://github.com/OpenListTeam/OpenList) 是一个用 Go 编写的网盘聚合/文件列表程序。本项目不修改 OpenList 的源码，而是通过 **Go 的 `c-shared` 构建模式** + 一个独立的 **C 导出文件**，把 OpenList 的核心能力封装成原生共享库：

- **Windows x64** → `openlist.dll`
- **Android arm64** → `libopenlist.so`

这样，非 Go 生态的项目（如 Flutter、Unity、C# WinForms、Android JNI 应用）就可以像调用普通原生库一样调用 OpenList，而不需要嵌入完整的 Go 运行时或启动独立进程。

---

## ✨ 核心思路

```
┌─────────────────┐     ┌──────────────────┐     ┌─────────────────────┐
│  本仓库          │     │  OpenList 源码    │     │  构建产物            │
│  c_export.go    │ ──▶ │  (upstream)      │ ──▶ │  openlist.dll / .so │
│  (//export 函数) │     │  go build -c-shared │   │  + openlist.h       │
└─────────────────┘     └──────────────────┘     └─────────────────────┘
```

- `c_export.go` 位于本仓库根目录，通过 Go 的 `//export FuncName` 指令把函数暴露给 C ABI。
- CI 在构建时会把 `c_export.go` 复制进 OpenList 源码目录，再执行 `go build -buildmode=c-shared`。
- 构建时会**自动生成配套的 C 头文件**（`openlist.h`），其中包含所有导出函数的签名，方便在 C/C++/C# 中声明调用。

---

## 🚀 如何使用（下载预编译产物）

本仓库不直接托管二进制文件，所有产物均由 **GitHub Actions 手动触发构建** 后以 Artifact 形式提供。

### 步骤

1. 打开本仓库的 **Actions** 页面。
2. 选择左侧的 **Build Cross-Platform Shared Libraries** 工作流。
3. 点击右侧的 **Run workflow** → 再次点击 **Run workflow** 确认。
4. 等待两个 Job 完成：
   - `build-windows-dll` → 产物名 **`openlist-windows-dll`**
   - `build-android-so` → 产物名 **`openlist-android-so`**
5. 在对应的 Workflow Run 页面底部 **Artifacts** 区域下载 zip 包。

> ⚠️ Artifact 默认保留 90 天（取决于仓库设置），建议下载后自行归档到 Release 或对象存储。

---

## 📦 产物说明

| 平台    | 产物文件         | 架构        | 说明                                               |
| ------- | ---------------- | ----------- | -------------------------------------------------- |
| Windows | `openlist.dll`   | x64 (amd64) | 由 `windows-latest` runner 编译，CGO 已开启        |
| Android | `libopenlist.so` | arm64-v8a   | 使用 NDK r26d 交叉编译，最低 API 24（Android 7.0） |

> 💡 `go build -buildmode=c-shared` 会同时生成一个同名的 `.h` 头文件。当前 workflow **仅上传了二进制**，如需头文件，可参考下方「本地构建」章节自行编译，或在 workflow 的 `upload-artifact` 步骤中把 `openlist.h` 一并加入 `path`。

---

## 🛠 本地构建

如果你希望自己编译（例如需要其他架构、需要头文件、或想修改导出函数），可以按以下步骤操作。

### 前置条件

- Go **1.23+**
- Windows：MinGW-w64（`gcc` 需在 PATH 中），或使用 MSVC 工具链
- Android：Android NDK **r26d**（或更新版本）

### Windows x64

```powershell
git clone https://github.com/OpenListTeam/OpenList.git openlist
cd openlist
Copy-Item ..\c_export.go .
$env:CGO_ENABLED = "1"
go build -buildmode=c-shared -trimpath -ldflags="-s -w" -o ..\openlist.dll .
```

产物：`openlist.dll` + `openlist.h`

### Android arm64

```bash
git clone https://github.com/OpenListTeam/OpenList.git openlist
cd openlist
cp ../c_export.go .

export GOOS=android
export GOARCH=arm64
export CGO_ENABLED=1
export NDK=/path/to/android-ndk-r26d
export CC=$NDK/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android24-clang
export CXX=$NDK/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android24-clang++

go build -buildmode=c-shared -trimpath -ldflags="-s -w" -o ../libopenlist.so .
```

产物：`libopenlist.so` + `libopenlist.h`

---

## 🔌 在其他语言中调用

构建产物遵循标准 C ABI，任何支持 FFI / P/Invoke / JNI 的语言都可以调用。

### C#

```csharp
using System.Runtime.InteropServices;

public static class OpenList {
    private const string Lib = "openlist";

    [DllImport(Lib, CallingConvention = CallingConvention.Cdecl)]
    public static extern int Start(...); // 与 c_export.go 中 //export 的函数签名一致
}
```

> 在 Windows 上把 `openlist.dll` 放到程序目录或 `PATH` 中；在 Android 上把 `libopenlist.so` 放入 `jniLibs/arm64-v8a/`。

### C / C++

```c
#include "openlist.h"

int main(void) {
    // 直接调用 openlist.h 中声明的函数
    return 0;
}
```

### Flutter（Dart FFI）

```dart
import 'dart:ffi';
import 'dart:io';

final dylib = Platform.isAndroid
    ? DynamicLibrary.open('libopenlist.so')
    : DynamicLibrary.open('openlist.dll');
```

---

## 📝 关于 `c_export.go`

`c_export.go` 是本仓库的**唯一自有源码**，负责定义对外暴露的接口。典型写法：

```go
package main

import "C"

//export Start
func Start() C.int {
    // 调用 OpenList 的启动逻辑
    return 0
}
```

注意事项：

- 文件**必须**位于 `package main`，且 import `"C"`。
- 导出的函数**必须**以 `//export Name` 注释开头，且紧贴函数声明，中间不能有空行。
- 函数参数与返回值**只能**使用 C 兼容的类型（`C.int`、`*C.char` 等）。
- 不要在本文件中写 `func main()`——`c-shared` 模式下由 Go 运行时自动处理。
- 建议配套提供 `openlist.h` 给使用者，或在 README 中列出所有导出签名。

---

## ⚠️ 注意事项

- **架构限制**：当前 workflow 只产出 Windows x64 与 Android arm64。如需 macOS / Linux / iOS / Android x86_64，可在 workflow 中追加 Job，或自行修改 `GOOS` / `GOARCH` / `CC`。
- **Go 版本对齐**：workflow 固定 `go-version: "1.23"`。若上游 OpenList 升级了 `go.mod`，需同步调整，否则可能编译失败。
- **Android 最低 API**：交叉编译使用 `aarch64-linux-android24-clang`，对应 `minSdkVersion = 24`。若你的 App 需要支持更低版本，请修改为 `android21-clang` 等。
- **调试信息已剥离**：`-ldflags="-s -w"` 会去掉符号表，便于分发但不利于崩溃分析。需要调试时去掉该参数。
- **许可证**：本仓库的 `c_export.go` 与 OpenList 上游代码可能采用不同的许可证，分发二进制前请确认两者的许可条款。

---

## 🤝 贡献

- 新增导出函数：修改 `c_export.go`，并更新本 README 的「在其他语言中调用」示例。
- 新增目标平台：在 `.github/workflows/` 中追加 Job，注意同步更新产物表与注意事项。
- 发现问题或有使用场景需求，欢迎提 Issue / PR。

---

## 📄 许可证

本仓库自身的构建脚本与 `c_export.go` 遵循仓库根目录的 LICENSE 文件；OpenList 上游代码请参阅 [OpenListTeam/OpenList](https://github.com/OpenListTeam/OpenList) 的许可证声明。
