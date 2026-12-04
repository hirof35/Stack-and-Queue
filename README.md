# Stack & Queue CLI (Go / Swift / JavaScript)
​標準入力からコマンドを受け取り、スタック（LIFO: 後入れ先出し）とキュー（FIFO: 先入れ先出し）の動作を確認するためのコンソールプログラム集です。Go、Swift、JavaScript（Node.js）の3言語で同じコマンド仕様の実装を用意しています。
​特徴
​同一コマンドでLIFOとFIFOを比較可能：PUSH / POP / PEEK によって、スタックとキューの取り出し順の違いを確認できます。
​キューのデキュー効率を考慮した実装：配列の先頭削除を繰り返す実装ではなく、head インデックスを進めて一定割合を超えたタイミングで切り詰める方式を採用しています。
​3言語での実装：Go（bufio.Scanner）、Swift（readLine()）、JavaScript（node:readline）それぞれの標準的な入出力スタイルで記述されています。
​使い方
​実行方法
​Go
go run main.go
swift 
main.swift
JavaScript (Node.js)
node main.mjs
※ import 構文を使用しているため、拡張子は .mjs または package.json に "type": "module" を設定して実行してください。
​対応コマンド
​標準入力から1行ずつコマンドを入力します（コマンド名は大文字・小文字を区別しません）。
コマンド 説明 例
PUSH <val> 値 <val> をスタックとキューに追加（空白を含む文字列も可） PUSH 10
POP スタックとキューからそれぞれ要素を1つ取り出して表示 POP
PEEK スタックとキューの次の要素を削除せずに参照・表示 PEEK
EXIT プログラムを終了 EXIT
実行例
Commands: PUSH <val> | POP | PEEK | EXIT
PUSH A
Pushed: A
PUSH B
Pushed: B
PEEK
Stack PEEK: B | Queue PEEK: A
POP
Stack POP: B | Queue POP: A
POP
Stack POP: A | Queue POP: B
POP
Empty
EXIT
今後の拡張アイデア
​スタックとキューの独立操作：SPUSH / SPOP と QPUSH / QPOP のように別コマンドで個別に操作する仕様への変更
​型変換・バリデーション：文字列ではなく整数（Int / Number）として扱い、数値以外の入力を弾く機能
​状態表示コマンド（PRINT / CLEAR）：現在の内部要素一覧の表示や全消去機能の追加
