-- EPG Aggregator
-- Required Astra 5.62-rc8 or newer
--
-- Installation:
-- 1. Install Astra: https://cesbo.com/astra/quick-start/
-- 2. Save script into the file: /etc/astra/epg.lua
-- 3. Change options in the script:
-- 3.1. epg_file - full path to the file to save EPG
-- 3.2. epg_save_interval - save EPG into the file each 60 seconds
-- 3.3. epg_server_port - port to receive EPG from Astra
-- 3.4. epg_expire - expiration time. Channel will be excluded from EPG if has no updates more than 24 hours
-- 3.5. epg_stalker - if true, convert <sub-title/> to <desc/>
-- 4. Launch Astra: astra /etc/astra/epg.lua --daemon
-- 5. In the Stream options (on Astra that receives channels), set EPG Export option. Format: JSON and Destination: http://server-address:5000 (server-address - ip address of the server with this script, 5000 - is a port number defined in the epg_server_port)
--

epg_file = "/tmp/epg.xml"
epg_save_interval = 60
epg_server_port = 5000
epg_expire = 24 * 60 * 60
epg_stalker = false

--

epg_list = {}

function epg_save()
    local channels = {}
    local items = {}

    local ctime = os.time()
    for id, data in pairs(epg_list) do
        if data.expire < ctime then
            epg_list[id] = nil
        else
            table.insert(channels, { id = id, name = data.name })
            for _, x in ipairs(data.items) do
                table.insert(items, x)
            end
        end
    end

    table.sort(channels, function(a, b)
        return a.id < b.id
    end)

    table.sort(items, function(a, b)
        if a.channel == b.channel then
            return a.start_ut < b.start_ut
        else
            return a.channel < b.channel
        end
    end)

    local result = epg_utils.format["xmltv"]({ channels = channels, items = items })
    local fd = assert(io.open(epg_file, "w"))
    fd:write(result.content)
    fd:close()
end

function on_http_request(server, client, request)
    if not request then
        return nil
    end

    if request.method == "GET" then
        if request.path == "/" or request.path == "/epg.xml" then
            local content = nil
            local fd = io.open(epg_file, "r")
            if not fd then
                server:abort(client, 404)
                return nil
            end

            local content = fd:read("*all")
            fd:close()

            server:send(client, {
                code = 200,
                headers = {
                    "Content-Type: application/xml",
                    "Connection: close",
                },
                content = content,
            })

            return nil
        end

        server:abort(client, 404)
        return nil
    end

    if not request.content then
        server:abort(client, 400)
        return nil
    end

    local data = json.decode(request.content)
    if not data or not data.items then
        server:abort(client, 400)
        return nil
    end

    if data.name then
        -- deprecated
        data.channels = {{ id = data.name, name = data.name }}

        for _,x in ipairs(data.items) do
            x.channel = data.name
        end

        data.name = nil
    end

    if not data.channels then
        server:abort(client, 400)
        return nil
    end

    if epg_stalker then
        for _,x in ipairs(data.items) do
            x["desc"], x["subtitle"] = x["subtitle"], nil
        end
    end

    local ch = data.channels[1]
    epg_list[ch.id] = {
        name = ch.name,
        items = data.items,
        expire = os.time() + epg_expire
    }

    server:send(client, {
        code = 200,
        headers = { "Connection: close" }
    })
end

options_usage = [[
    -o FILE             Full path to the file to save EPG
    -p PORT             Port to receive EPG from Astra instances
                        Default: 5000
    --interval SECONDS  Interval to save EPG into the file.
                        Default: 60 seconds
    --expire HOURS      Delay before exclude channel from EPG.
                        Default: 24 hours
    --stalker           Rename <sub-title> tag to <desc>
]]

options = {
    ["-o"] = function(idx)
        epg_file = argv[idx + 1]
        return 1
    end,
    ["-p"] = function(idx)
        epg_server_port = tonumber(argv[idx + 1])
        if not epg_server_port then
            log.error("[EPG] wrong port value")
            astra.exit()
        end
        return 1
    end,
    ["--interval"] = function(idx)
        epg_save_interval = tonumber(argv[idx + 1])
        return 1
    end,
    ["--expire"] = function(idx)
        epg_expire = tonumber(argv[idx + 1]) * 60 * 60
        return 1
    end,
    ["--stalker"] = function(idx)
        epg_stalker = true
        return 0
    end,
}

function main()
    timer({
        interval = epg_save_interval,
        callback = function()
            epg_save()
        end
    })

    local s = http_server({
        port = epg_server_port,
    })
    s:insert("/*", on_http_request)
end

