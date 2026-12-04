// scd-proxy: feasibility test for a YubiKey touch notifier.
// Sits between gpg-agent and the real scdaemon, relays every byte unchanged,
// and logs only the Assuan verb of each line plus timing. Arguments and data
// lines (which can carry a PIN) are never written to the log.
//
// Build (no toolchain needed, uses the compiler shipped with Windows):
//   & "$env:WINDIR\Microsoft.NET\Framework64\v4.0.30319\csc.exe" /nologo /out:scd-proxy.exe scd-proxy.cs

using System;
using System.Diagnostics;
using System.IO;
using System.Text;
using System.Threading;

static class ScdProxy
{
    const string RealScdaemon = @"C:\Program Files\GnuPG\bin\scdaemon.exe";

    static readonly string LogPath = Path.Combine(Path.GetTempPath(), "scd-proxy.log");
    static readonly Stopwatch Clock = Stopwatch.StartNew();
    static readonly object Gate = new object();
    static long lastFromAgent;

    static void Log(string text)
    {
        lock (Gate)
        {
            try
            {
                File.AppendAllText(LogPath, string.Format("{0}  {1}\r\n",
                    DateTime.Now.ToString("HH:mm:ss.fff"), text));
            }
            catch { }
        }
    }

    static void Emit(string verb, bool fromAgent)
    {
        long now = Clock.ElapsedMilliseconds;
        if (fromAgent)
        {
            Interlocked.Exchange(ref lastFromAgent, now);
            Log("agent -> " + verb);
        }
        else
        {
            long waited = now - Interlocked.Read(ref lastFromAgent);
            Log("scd   <- " + verb + "   (+" + waited + " ms)");
        }
    }

    static void Pump(Stream source, Stream dest, bool fromAgent)
    {
        byte[] buf = new byte[8192];
        StringBuilder verb = new StringBuilder();
        // 0 = reading verb, 1 = reading keyword, 2 = skipping rest of line.
        // The keyword (second word) is captured only for INQUIRE and S lines
        // coming FROM scdaemon. Agent lines never get past the verb, and
        // nothing after the keyword is ever read: S PINCACHE_PUT carries the
        // PIN in its arguments.
        int phase = 0;
        try
        {
            int n;
            while ((n = source.Read(buf, 0, buf.Length)) > 0)
            {
                dest.Write(buf, 0, n);
                dest.Flush();

                for (int i = 0; i < n; i++)
                {
                    byte b = buf[i];
                    if (b == (byte)'\n')
                    {
                        if (verb.Length > 0) Emit(verb.ToString().TrimEnd(), fromAgent);
                        verb.Length = 0;
                        phase = 0;
                    }
                    else if (phase == 2)
                    {
                    }
                    else if (b == (byte)' ' || b == (byte)'\r')
                    {
                        string v = verb.ToString();
                        if (phase == 0 && !fromAgent && (v == "S" || v == "INQUIRE"))
                        {
                            verb.Append(' ');
                            phase = 1;
                        }
                        else phase = 2;
                    }
                    else if (verb.Length < 40)
                    {
                        verb.Append((char)b);
                    }
                }
            }
        }
        catch (IOException) { }
        catch (ObjectDisposedException) { }

        try { dest.Close(); } catch { }
        Log(fromAgent ? "agent closed its pipe" : "scdaemon closed its pipe");
    }

    static int Main(string[] args)
    {
        StringBuilder cmd = new StringBuilder();
        foreach (string arg in args)
        {
            // Experiment: --server opens no S.scdaemon socket, so gpg-agent
            // cannot route a second session around the proxy.
            string a = arg == "--multi-server" ? "--server" : arg;
            if (cmd.Length > 0) cmd.Append(' ');
            cmd.Append(a.IndexOf(' ') >= 0 ? "\"" + a + "\"" : a);
        }

        ProcessStartInfo psi = new ProcessStartInfo(RealScdaemon, cmd.ToString());
        psi.UseShellExecute = false;
        psi.RedirectStandardInput = true;
        psi.RedirectStandardOutput = true;
        psi.CreateNoWindow = true;

        Log("proxy started, args: " + cmd);

        Process scd;
        try { scd = Process.Start(psi); }
        catch (Exception e) { Log("failed to start scdaemon: " + e.Message); return 2; }

        Stream agentIn = Console.OpenStandardInput();
        Stream agentOut = Console.OpenStandardOutput();
        Stream scdIn = scd.StandardInput.BaseStream;
        Stream scdOut = scd.StandardOutput.BaseStream;

        Thread up = new Thread(delegate() { Pump(agentIn, scdIn, true); });
        up.IsBackground = true;
        up.Start();

        Pump(scdOut, agentOut, false);

        scd.WaitForExit();
        Log("scdaemon exited with code " + scd.ExitCode);
        return scd.ExitCode;
    }
}