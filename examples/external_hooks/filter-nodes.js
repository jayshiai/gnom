const fs = require('fs');

function filterNodes(data) {
  if (!data.nodes || !Array.isArray(data.nodes)) {
    return { nodes: [] };
  }

  const filteredNodes = data.nodes.filter(node => {
    if (node.file && node.file.includes('_test.')) {
      return false;
    }

    if (node.file && node.file.includes('/vendor/')) {
      return false;
    }

    if (node.file && node.file.includes('/node_modules/')) {
      return false;
    }

    if (node.name && node.name.startsWith('_') && node.type !== 'function') {
      return false;
    }

    if (node.type === 'function' && node.loc < 3) {
      return false;
    }

    return true;
  });

  return { nodes: filteredNodes };
}

try {
  const input = JSON.parse(fs.readFileSync(0, 'utf-8'));
  const output = filterNodes(input);
  console.log(JSON.stringify(output));
} catch (error) {
  console.error(JSON.stringify({ error: error.message }));
  process.exit(1);
}
