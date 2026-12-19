package repo

import (
	"io"

	"github.com/faws-vcs/faws/faws/repo/cas"
	"github.com/faws-vcs/faws/faws/repo/queue"
)

func (repo *Repository) WriteArchive(writer io.Writer, ref ...string) (err error) {
	var vq visitor_queue
	vq.init()

	var archive_writer cas.PackArchiveWriter
	if err = archive_writer.Open(writer); err != nil {
		return
	}

	for _, r := range ref {
		var object cas.ContentID
		object, err = repo.ParseRef(r)
		if err != nil {
			return
		}
		vq.object_queue.Push(object)
	}

	err = repo.visit_all_in_queue(&vq)
	if err != nil {
		return
	}

	// load all object ids and sort descending by size
	var object_list queue.OrderedSet[object_pack_job]
	object_list.Init()

	if err = repo.objects.List(func(packed bool, id cas.ContentID) (err error) {
		var (
			size int64
		)
		size, err = repo.objects.Stat(id)
		if err != nil {
			return
		}
		var job object_pack_job
		job.id = id
		job.size = uint32(size)
		if vq.object_queue.Contains(id) {
			// this object will end up the final pack,
			job.include = true
			object_list.Push(job)
		}
		return
	}); err != nil {
		return
	}

	vq.destroy()

	// var pack_objects event.NotifyParams
	// pack_objects.Stage = event.StagePackObjects
	// repo.notify(event.NotifyBeginStage, &pack_objects)

	for {
		object, popped := object_list.Pop()
		if !popped {
			break
		}
		var (
			prefix  cas.Prefix
			content []byte
		)
		prefix, content, err = repo.objects.Load(object.id)
		if err != nil {
			break
		}
		_, err = archive_writer.WriteObject(prefix, content)
		if err != nil {
			break
		}
	}

	// pack_objects.Success = err == nil
	// repo.notify(event.NotifyCompleteStage, &pack_objects)
	// if err != nil {
	// 	return
	// }

	return
}
