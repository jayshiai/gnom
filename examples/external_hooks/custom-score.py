#!/usr/bin/env python3
import json
import sys


def calculate_score(node, _graph):
    score = 5

    if node.get('complexity', 0) > 10:
        score += 2
    elif node.get('complexity', 0) > 5:
        score += 1

    if node.get('fan_in', 0) > 5:
        score += 2
    elif node.get('fan_in', 0) > 2:
        score += 1

    if node.get('fan_out', 0) > 5:
        score += 1

    if node.get('loc', 0) > 50:
        score += 1

    if node.get('type') == 'function' and node.get('signature'):
        if 'export' in node.get('source', '').lower():
            score += 1

    return min(score, 10)


def main():
    try:
        input_data = json.load(sys.stdin)
        node = input_data.get('node', {})
        graph = input_data.get('graph', {})

        score = calculate_score(node, graph)

        print(json.dumps({ "score": score }))
    except Exception as e:
        print(json.dumps({ "error": str(e) }))
        sys.exit(1)


if __name__ == "__main__":
    main()
