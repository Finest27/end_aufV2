with open("thepress_bot_go/internal/infra/api/static/script.js", "r") as f:
    content = f.read()

content = content.replace("document.getElementById('edit-content').value = item.rewritten_content?.String || item.content || \"\";", "document.getElementById('edit-content').value = getNullStr(item.rewritten_content) || item.content || \"\";")

with open("thepress_bot_go/internal/infra/api/static/script.js", "w") as f:
    f.write(content)
