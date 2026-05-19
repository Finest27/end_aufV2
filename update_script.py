import re

with open("thepress_bot_go/internal/infra/api/static/script.js", "r") as f:
    content = f.read()

get_null_str = """
function getNullStr(obj) {
    if (!obj) return "";
    if (typeof obj === "string") return obj;
    if (obj.Valid && typeof obj.String === "string") return obj.String;
    return "";
}
"""

if "function getNullStr" not in content:
    content = content.replace("function escapeHTML", get_null_str + "\nfunction escapeHTML")

# Fix imgUrl
content = re.sub(r'let imgUrl = item\.image_url\?\.String \|\| item\.image_url \|\| "";',
                 r'let imgUrl = getNullStr(item.image_url);', content)

# Fix prev-content
content = content.replace("item.rewritten_content?.String || item.content;",
                          "getNullStr(item.rewritten_content) || item.content;")

# Fix badges
content = content.replace("addBadge(item.category?.String,",
                          "addBadge(getNullStr(item.category),")

content = content.replace("if (item.focus_keywords?.String) {\n            item.focus_keywords.String.split(',').forEach",
                          """const keywords = getNullStr(item.focus_keywords);
        if (keywords) {
            keywords.split(',').forEach""")

# Fix edit-modal
content = content.replace("item.meta_description?.String ||", "getNullStr(item.meta_description) ||")
content = content.replace("item.focus_keywords?.String ||", "getNullStr(item.focus_keywords) ||")
content = content.replace("item.tags?.String ||", "getNullStr(item.tags) ||")

# Fix fragment for DocumentFragment optimization in pollQueue
fragment_logic = """        if (!queueBody) return;
        queueBody.innerHTML = queue.length ? "" : '<tr><td colspan="4" class="py-12 text-center text-slate-500 italic">Հերթը դատարկ է</td></tr>';
        const fragment = document.createDocumentFragment();
        queue.forEach(item => {"""

content = content.replace("""        if (!queueBody) return;
        queueBody.innerHTML = queue.length ? "" : '<tr><td colspan="4" class="py-12 text-center text-slate-500 italic">Հերթը դատարկ է</td></tr>';
        queue.forEach(item => {""", fragment_logic)

append_logic = """            fragment.appendChild(tr);
        });
        if (queue.length) {
            queueBody.appendChild(fragment);
        }
    } catch(e) {}"""

content = content.replace("""            queueBody.appendChild(tr);
        });
    } catch(e) {}""", append_logic)

with open("thepress_bot_go/internal/infra/api/static/script.js", "w") as f:
    f.write(content)
