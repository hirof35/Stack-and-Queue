import readline from "node:readline";

class Stack {
  #items = [];

  push(value) {
    this.#items.push(value);
  }

  pop() {
    return this.#items.length > 0 ? this.#items.pop() : undefined;
  }

  peek() {
    return this.#items.length > 0
      ? this.#items[this.#items.length - 1]
      : undefined;
  }
}

class Queue {
  #items = [];
  #head = 0;

  push(value) {
    this.#items.push(value);
  }

  pop() {
    if (this.#head >= this.#items.length) return undefined;
    const value = this.#items[this.#head++];
    if (this.#head * 2 > this.#items.length) {
      this.#items = this.#items.slice(this.#head);
      this.#head = 0;
    }
    return value;
  }

  peek() {
    return this.#head < this.#items.length ? this.#items[this.#head] : undefined;
  }
}

const stack = new Stack();
const queue = new Queue();

console.log("Commands: PUSH <val> | POP | PEEK | EXIT");

const rl = readline.createInterface({
  input: process.stdin,
  output: process.stdout,
});

rl.on("line", (line) => {
  const parts = line.trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return;

  const cmd = parts[0].toUpperCase();

  if (cmd === "EXIT") {
    rl.close();
    return;
  }

  if (cmd === "PUSH") {
    if (parts.length < 2) {
      console.log("Usage: PUSH <val>");
      return;
    }
    const val = parts.slice(1).join(" ");
    stack.push(val);
    queue.push(val);
    console.log(`Pushed: ${val}`);
  } else if (cmd === "POP") {
    const sVal = stack.pop();
    const qVal = queue.pop();
    if (sVal === undefined || qVal === undefined) {
      console.log("Empty");
    } else {
      console.log(`Stack POP: ${sVal} | Queue POP: ${qVal}`);
    }
  } else if (cmd === "PEEK") {
    const sVal = stack.peek();
    const qVal = queue.peek();
    if (sVal === undefined || qVal === undefined) {
      console.log("Empty");
    } else {
      console.log(`Stack PEEK: ${sVal} | Queue PEEK: ${qVal}`);
    }
  } else {
    console.log("Unknown command");
  }
});
