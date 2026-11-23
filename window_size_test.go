package main

import (
	"testing"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func makeTestScreen(isCurrent, isPrimary bool, width, height int) runtime.Screen {
	s := runtime.Screen{
		IsCurrent: isCurrent,
		IsPrimary: isPrimary,
		Width:     width,
		Height:    height,
	}
	s.Size.Width = width
	s.Size.Height = height
	return s
}

func TestSelectTargetScreen(t *testing.T) {
	tests := []struct {
		name      string
		screens   []runtime.Screen
		wantWidth int
		wantOK    bool
	}{
		{
			name:      "空スライスの場合はfalseを返す",
			screens:   nil,
			wantWidth: 0,
			wantOK:    false,
		},
		{
			name: "単一画面の場合はその画面を返す",
			screens: []runtime.Screen{
				makeTestScreen(false, false, 1280, 720),
			},
			wantWidth: 1280,
			wantOK:    true,
		},
		{
			name: "IsCurrentがない場合はIsPrimaryを優先する",
			screens: []runtime.Screen{
				makeTestScreen(false, false, 1920, 1080),
				makeTestScreen(false, true, 1280, 720),
			},
			wantWidth: 1280,
			wantOK:    true,
		},
		{
			name: "IsCurrentはIsPrimaryより優先される",
			screens: []runtime.Screen{
				makeTestScreen(false, true, 1920, 1080),
				makeTestScreen(true, false, 1280, 720),
			},
			wantWidth: 1280,
			wantOK:    true,
		},
		{
			name: "フラグ未設定時は先頭画面にフォールバックする",
			screens: []runtime.Screen{
				makeTestScreen(false, false, 1366, 768),
				makeTestScreen(false, false, 1920, 1080),
			},
			wantWidth: 1366,
			wantOK:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := selectTargetScreen(tt.screens)
			if ok != tt.wantOK {
				t.Fatalf("selectTargetScreen() ok = %v, want %v", ok, tt.wantOK)
			}
			if got.Size.Width != tt.wantWidth {
				t.Fatalf("selectTargetScreen() Size.Width = %d, want %d", got.Size.Width, tt.wantWidth)
			}
		})
	}
}

func TestClampWindowSizeToScreen(t *testing.T) {
	tests := []struct {
		name          string
		currentWidth  int
		currentHeight int
		screenWidth   int
		screenHeight  int
		wantWidth     int
		wantHeight    int
		wantAdjusted  bool
	}{
		{
			name:          "HD(1280x720)環境では初期サイズ1120x620がそのまま収まる",
			currentWidth:  defaultWindowWidth,
			currentHeight: defaultWindowHeight,
			screenWidth:   1280,
			screenHeight:  720,
			wantWidth:     1120,
			wantHeight:    620,
			wantAdjusted:  false,
		},
		{
			name:          "WXGA(1366x768)環境では初期サイズ1120x620が維持される",
			currentWidth:  defaultWindowWidth,
			currentHeight: defaultWindowHeight,
			screenWidth:   1366,
			screenHeight:  768,
			wantWidth:     1120,
			wantHeight:    620,
			wantAdjusted:  false,
		},
		{
			name:          "FullHD(1920x1080)環境では初期サイズ1120x620が維持される",
			currentWidth:  defaultWindowWidth,
			currentHeight: defaultWindowHeight,
			screenWidth:   1920,
			screenHeight:  1080,
			wantWidth:     1120,
			wantHeight:    620,
			wantAdjusted:  false,
		},
		{
			name:          "極小画面(1024x600)では安全マージン込みのサイズに縮小される",
			currentWidth:  defaultWindowWidth,
			currentHeight: defaultWindowHeight,
			screenWidth:   1024,
			screenHeight:  600,
			wantWidth:     944,
			wantHeight:    500,
			wantAdjusted:  true,
		},
		{
			name:          "高DPI相当の狭小画面(960x540)では安全マージン込みのサイズに縮小される",
			currentWidth:  defaultWindowWidth,
			currentHeight: defaultWindowHeight,
			screenWidth:   960,
			screenHeight:  540,
			wantWidth:     880,
			wantHeight:    440,
			wantAdjusted:  true,
		},
		{
			name:          "超極小画面(300x200)でも画面サイズ以下へクランプされる",
			currentWidth:  defaultWindowWidth,
			currentHeight: defaultWindowHeight,
			screenWidth:   300,
			screenHeight:  200,
			wantWidth:     300,
			wantHeight:    200,
			wantAdjusted:  true,
		},
		{
			name:          "画面幅が0以下の場合は調整せず元のサイズを返す",
			currentWidth:  defaultWindowWidth,
			currentHeight: defaultWindowHeight,
			screenWidth:   0,
			screenHeight:  720,
			wantWidth:     defaultWindowWidth,
			wantHeight:    defaultWindowHeight,
			wantAdjusted:  false,
		},
		{
			name:          "画面高さが負値の場合は調整せず元のサイズを返す",
			currentWidth:  defaultWindowWidth,
			currentHeight: defaultWindowHeight,
			screenWidth:   1280,
			screenHeight:  -1,
			wantWidth:     defaultWindowWidth,
			wantHeight:    defaultWindowHeight,
			wantAdjusted:  false,
		},
		{
			name:          "現在ウィンドウ幅が0以下の場合は調整しない",
			currentWidth:  0,
			currentHeight: defaultWindowHeight,
			screenWidth:   1280,
			screenHeight:  720,
			wantWidth:     0,
			wantHeight:    defaultWindowHeight,
			wantAdjusted:  false,
		},
		{
			name:          "現在ウィンドウ高さが負値の場合は調整しない",
			currentWidth:  defaultWindowWidth,
			currentHeight: -10,
			screenWidth:   1280,
			screenHeight:  720,
			wantWidth:     defaultWindowWidth,
			wantHeight:    -10,
			wantAdjusted:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotWidth, gotHeight, gotAdjusted := clampWindowSizeToScreen(
				tt.currentWidth,
				tt.currentHeight,
				tt.screenWidth,
				tt.screenHeight,
			)
			if gotWidth != tt.wantWidth || gotHeight != tt.wantHeight || gotAdjusted != tt.wantAdjusted {
				t.Fatalf(
					"clampWindowSizeToScreen(%d, %d, %d, %d) = (%d, %d, %v), want (%d, %d, %v)",
					tt.currentWidth,
					tt.currentHeight,
					tt.screenWidth,
					tt.screenHeight,
					gotWidth,
					gotHeight,
					gotAdjusted,
					tt.wantWidth,
					tt.wantHeight,
					tt.wantAdjusted,
				)
			}
		})
	}
}
