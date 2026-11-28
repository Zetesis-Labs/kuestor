import com.sun.jdi.*;
import com.sun.jdi.connect.*;
import com.sun.jdi.event.*;
import com.sun.jdi.request.*;
import java.util.*;

public final class TrazaExcepciones {
    public static void main(String[] args) throws Exception {
        AttachingConnector con = null;
        for(AttachingConnector c:Bootstrap.virtualMachineManager().attachingConnectors()) {
            if(c.name().equals("com.sun.jdi.SocketAttach")) con=c;
        }
        if(con==null) throw new IllegalStateException("No existe SocketAttach");
        Map<String,Connector.Argument> opciones = con.defaultArguments();
        opciones.get("hostname").setValue("127.0.0.1");
        opciones.get("port").setValue("5005");
        VirtualMachine vm=null;
        for(int i=0;i<100;i++) {
            try { vm=con.attach(opciones); break; }
            catch(java.net.ConnectException e) { Thread.sleep(100); }
        }
        if(vm==null) throw new IllegalStateException("No se pudo conectar al ensayo");
        ExceptionRequest req=vm.eventRequestManager().createExceptionRequest(null,true,true);
        req.setSuspendPolicy(EventRequest.SUSPEND_EVENT_THREAD);
        req.enable();vm.resume();
        try {
            while(true) {
                EventSet eventos=vm.eventQueue().remove();
                for(Event ev:eventos) {
                    if(ev instanceof VMDeathEvent || ev instanceof VMDisconnectEvent) return;
                    if(ev instanceof ExceptionEvent) {
                        ExceptionEvent e=(ExceptionEvent)ev;
                        ObjectReference ex=e.exception();
                        Field f=ex.referenceType().fieldByName("detailMessage");
                        System.out.println("EXCEPCION: "+ex.referenceType().name()+": "+(f==null?"":ex.getValue(f)));
                        for(StackFrame frame:e.thread().frames()) System.out.println("  "+frame.location());
                    }
                }
                eventos.resume();
            }
        } catch(VMDisconnectedException e) { }
    }
}
