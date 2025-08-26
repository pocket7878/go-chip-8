# Go CHIP-8 Emulator

CHIP-8エミュレータのGo実装です。[Ebiten](https://github.com/hajimehoshi/ebiten)ゲームエンジンを使用して開発されています。

## 概要

CHIP-8は1970年代に開発された仮想マシン/インタープリタ型プログラミング言語です。このプロジェクトはそのエミュレータをGoで実装したものです。

## 機能

- CHIP-8の全命令セットをサポート
- 64x32ピクセルのモノクロディスプレイ（12倍スケール表示）
- 16キーのヘキサデシマルキーパッド入力
- サウンドタイマーによるビープ音再生
- 60Hz表示更新、600Hz CPU実行速度

## 必要環境

- Go 1.24.4以上
- Ebiten v2.8.8

## インストール

```bash
git clone https://github.com/pocket7878/go-chip-8.git
cd go-chip-8
go mod download
```

## 使用方法

```bash
go run . <ROM_FILE>
```

例:
```bash
go run . games/pong.ch8
```

## キーマッピング

CHIP-8の16キーパッドは以下のようにキーボードにマッピングされています:

```
CHIP-8キー      キーボード
1 2 3 C         1 2 3 4
4 5 6 D         Q W E R
7 8 9 E         A S D F
A 0 B F         Z X C V
```

## プロジェクト構成

- `main.go` - メインエントリポイント、ゲームループ、描画処理
- `chip8.go` - CHIP-8仮想マシンの実装
- `beep/beep.go` - サウンド再生機能

## ライセンス

このプロジェクトはApache License 2.0の下でライセンスされています。詳細は[LICENCE](./LICENCE)ファイルを参照してください。

## 参考資料

- [CHIP-8 Wikipedia](https://en.wikipedia.org/wiki/CHIP-8)
- [Cowgod's Chip-8 Technical Reference](http://devernay.free.fr/hacks/chip8/C8TECH10.HTM)