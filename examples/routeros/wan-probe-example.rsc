# WAN 2段プローブの例 (RouterOS)
#
# docs/operations/wan-probe.md の計測方式を一般化した例です。
# 本番投入を想定しない例であり、実インターフェース名、実回線情報、
# 実際の宛先は含めていません。そのまま貼り付けて使わないでください。
#
# 毎分スケジューラから実行し、回線ごとに2行をメモリ上のログへ出す:
#   WANPROBE1|wan=<name>|gw=<ip>|sent=<n>|recv=<n>|summs=<ms>|maxms=<ms>
#     第1段: 代表宛先 (文書用アドレス) への到達性
#   WANPROBEGW|wan=<name>|gw=<ip>|sent=<n>|recv=<n>|summs=<ms>|maxms=<ms>
#     第2段: DHCPゲートウェイ (宅内HGW) 自身への到達性
#
# 注意:
# - interface= を指定する ping は宛先を on-link とみなす実装がある。
#   第1段の宛先には、ゲートウェイ経由で到達できるよう宛先固有の
#   経路 (/32) が別途必要 (wan-probe.md の「落とし穴」を参照)。
# - 応答の判定は、結果エントリに "time" があるかどうかで行う。
#   タイムアウト側のエントリは "status" を持ち "time" を持たない。
:local target "198.51.100.1"
:local specs {{"isp-a";"ether1-wan"};{"isp-b";"ether2-wan"}}
:foreach spec in=$specs do={
  :local wn ($spec->0)
  :local ifc ($spec->1)
  :local gw ""
  :local dc [/ip dhcp-client find where interface=$ifc]
  :if ([:len $dc] = 1) do={ :set gw [:tostr [/ip dhcp-client get $dc gateway]] }
  :local res [/ping $target count=10 interval=100ms interface=$ifc as-value]
  :local sent [:len $res]
  :local recv 0
  :local sum 00:00:00
  :local max 00:00:00
  :foreach p in=$res do={
    :if ([:typeof ($p->"time")] = "time") do={
      :set recv ($recv + 1)
      :local t ($p->"time")
      :set sum ($sum + $t)
      :if ($t > $max) do={ :set max $t }
    }
  }
  :local summs ($sum / 00:00:00.001)
  :local maxms ($max / 00:00:00.001)
  :log info ("WANPROBE1|wan=" . $wn . "|gw=" . $gw . "|sent=" . $sent . "|recv=" . $recv . "|summs=" . $summs . "|maxms=" . $maxms)
  :if ([:len $gw] > 0) do={
    :local gres [/ping $gw count=10 interval=100ms interface=$ifc as-value]
    :local gsent [:len $gres]
    :local grecv 0
    :local gsum 00:00:00
    :local gmax 00:00:00
    :foreach p in=$gres do={
      :if ([:typeof ($p->"time")] = "time") do={
        :set grecv ($grecv + 1)
        :local t ($p->"time")
        :set gsum ($gsum + $t)
        :if ($t > $gmax) do={ :set gmax $t }
      }
    }
    :local gsumms ($gsum / 00:00:00.001)
    :local gmaxms ($gmax / 00:00:00.001)
    :log info ("WANPROBEGW|wan=" . $wn . "|gw=" . $gw . "|sent=" . $gsent . "|recv=" . $grecv . "|summs=" . $gsumms . "|maxms=" . $gmaxms)
  }
}
