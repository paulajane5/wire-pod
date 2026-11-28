package sdkapp

import (
	"context"
	"time"

	"github.com/fforchino/vector-go-sdk/pkg/vectorpb"
	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

func assumeBehaviorControl(robot *Robot, priority string) {
	prio := vectorpb.ControlRequest_DEFAULT
	if priority == "high" {
		prio = vectorpb.ControlRequest_OVERRIDE_BEHAVIORS
	}
	release, done, _ := robot.bc.start(robot.Ctx)
	go holdBehaviorControl(robot, prio, release, done)
}

func releaseBehaviorControl(robot *Robot) {
	robot.bc.stop()
}

func sayText(robotObj *Robot, text string) error {
	if robotObj.bc.running() {
		_, err := robotObj.Vector.Conn.SayText(
			robotObj.Ctx,
			&vectorpb.SayTextRequest{
				DurationScalar: 1,
				UseVectorVoice: true,
				Text:           text,
			},
		)
		return err
	}

	streamCtx, cancel := context.WithTimeout(robotObj.Ctx, 15*time.Second)
	defer cancel()
	stream, err := robotObj.Vector.Conn.BehaviorControl(streamCtx)
	if err != nil {
		logger.Println("SayText BehaviorControl error: ", err)
		return err
	}
	err = stream.Send(&vectorpb.BehaviorControlRequest{
		RequestType: &vectorpb.BehaviorControlRequest_ControlRequest{
			ControlRequest: &vectorpb.ControlRequest{
				Priority: vectorpb.ControlRequest_OVERRIDE_BEHAVIORS,
			},
		},
	})
	if err != nil {
		logger.Println("SayText BehaviorControl send error: ", err)
		return err
	}
	for {
		ctrlresp, err := stream.Recv()
		if err != nil {
			logger.Println("SayText BehaviorControl recv error: ", err)
			return err
		}
		if ctrlresp.GetControlGrantedResponse() != nil {
			break
		}
	}
	defer func() {
		stream.Send(&vectorpb.BehaviorControlRequest{
			RequestType: &vectorpb.BehaviorControlRequest_ControlRelease{
				ControlRelease: &vectorpb.ControlRelease{},
			},
		})
	}()

	_, err = robotObj.Vector.Conn.SayText(
		streamCtx,
		&vectorpb.SayTextRequest{
			DurationScalar: 1,
			UseVectorVoice: true,
			Text:           text,
		},
	)
	if err != nil {
		logger.Println("SayText error: ", err)
		return err
	}
	return nil
}

func holdBehaviorControl(robot *Robot, prio vectorpb.ControlRequest_Priority, release context.Context, done func()) {
	defer done()
	streamCtx, cancel := context.WithCancel(robot.Ctx)
	defer cancel()
	stream, err := robot.Vector.Conn.BehaviorControl(streamCtx)
	if err != nil {
		logger.Println("Behavior control error: ", err)
		return
	}
	err = stream.Send(&vectorpb.BehaviorControlRequest{
		RequestType: &vectorpb.BehaviorControlRequest_ControlRequest{
			ControlRequest: &vectorpb.ControlRequest{
				Priority: prio,
			},
		},
	})
	if err != nil {
		logger.Println("Behavior control error: ", err)
		return
	}
	go func() {
		for {
			if _, err := stream.Recv(); err != nil {
				return
			}
		}
	}()
	<-release.Done()
	err = stream.Send(&vectorpb.BehaviorControlRequest{
		RequestType: &vectorpb.BehaviorControlRequest_ControlRelease{
			ControlRelease: &vectorpb.ControlRelease{},
		},
	})
	if err != nil && streamCtx.Err() == nil {
		logger.Println("Behavior control release error: ", err)
	}
}
