import Foundation

struct Stack<T> {
    private var items: [T] = []

    mutating func push(_ value: T) {
        items.append(value)
    }

    mutating func pop() -> T? {
        items.popLast()
    }

    func peek() -> T? {
        items.last
    }
}

struct Queue<T> {
    private var items: [T] = []
    private var head: Int = 0

    mutating func push(_ value: T) {
        items.append(value)
    }

    mutating func pop() -> T? {
        guard head < items.count else { return nil }
        let value = items[head]
        head += 1
        if head * 2 > items.count {
            items.removeFirst(head)
            head = 0
        }
        return value
    }

    func peek() -> T? {
        guard head < items.count else { return nil }
        return items[head]
    }
}

var stack = Stack<String>()
var queue = Queue<String>()

print("Commands: PUSH <val> | POP | PEEK | EXIT")

while let line = readLine() {
    let parts = line.split(separator: " ", omittingEmptySubsequences: true).map(String.init)
    guard let first = parts.first else { continue }

    switch first.uppercased() {
    case "EXIT":
        exit(0)
    case "PUSH":
        guard parts.count >= 2 else {
            print("Usage: PUSH <val>")
            continue
        }
        let val = parts.dropFirst().joined(separator: " ")
        stack.push(val)
        queue.push(val)
        print("Pushed: \(val)")
    case "POP":
        if let sVal = stack.pop(), let qVal = queue.pop() {
            print("Stack POP: \(sVal) | Queue POP: \(qVal)")
        } else {
            print("Empty")
        }
    case "PEEK":
        if let sVal = stack.peek(), let qVal = queue.peek() {
            print("Stack PEEK: \(sVal) | Queue PEEK: \(qVal)")
        } else {
            print("Empty")
        }
    default:
        print("Unknown command")
    }
}
