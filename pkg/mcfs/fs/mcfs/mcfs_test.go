package mcfs

import (
	"crypto/md5"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"

	"github.com/materials-commons/hydra/pkg/mcdb/mcmodel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFlags(t *testing.T) {
	flagsForAppend := 33793

	topFlagsMask := 0x00000001

	fmt.Println("flagsForAppend & topFlagsMask =", flagsForAppend&topFlagsMask)
	fmt.Println("O_RDONLY & topFlagsMask =", syscall.O_RDONLY&topFlagsMask)
	fmt.Println("O_RDWR & topFlagsMask =", syscall.O_RDWR&topFlagsMask)
	fmt.Println("O_WRONLY & topFlagsMask =", syscall.O_WRONLY&topFlagsMask)

	if flagSet(flagsForAppend, syscall.O_APPEND) {
		fmt.Println("flagsForAppend has O_APPEND set")
	}

	if flagSet(flagsForAppend, syscall.O_RDONLY) {
		fmt.Println("flagsForAppend O_RDONLY set")
	}

	flagsForWrite := 32769

	if flagSet(flagsForWrite, syscall.O_APPEND) {
		fmt.Println("flagsForWrite has O_APPEND set")
	}

	if flagSet(flagsForWrite, syscall.O_RDONLY) {
		fmt.Println("flagsForWrite O_RDONLY set")
	}
}

func TestListingTransferRequestProjects(t *testing.T) {
	tc := newTestCase(t, &fsTestOptions{})
	require.NotNil(t, tc)

	var tests = []struct {
		name        string
		dir         string
		numEntries  int
		errExpected bool
	}{
		{name: "list transfers", dir: tc.mntDir, numEntries: 1, errExpected: false},
		{name: "project does not exist", dir: filepath.Join(tc.mntDir, "abc123"), numEntries: 0, errExpected: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			entries, err := os.ReadDir(test.dir)
			if test.errExpected {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.Len(t, entries, test.numEntries)
				// test only returns transfer
				entry := entries[0]
				require.True(t, entry.IsDir())
				require.Equal(t, tc.transferRequest.UUID, entry.Name())
			}
		})
	}
}

//func TestListingTransferRequestProjectUsers(t *testing.T) {
//	// newTestCase creates a single project that has id 1, with a single user
//	// with id 1
//
//	var tests = []struct {
//		name        string
//		dir         string
//		numEntries  int
//		errExpected bool
//	}{
//		{name: "test existing user exists", dir: "/tmp/mnt/mcfs/1", numEntries: 1, errExpected: false},
//		{name: "test user does not exist", dir: "/tmp/mnt/mcfs/2", numEntries: 0, errExpected: true},
//	}
//
//	tc := newTestCase(t, &fsTestOptions{})
//	require.NotNil(t, tc)
//
//	for _, test := range tests {
//		t.Run(test.name, func(t *testing.T) {
//			entries, err := os.ReadDir(test.dir)
//			if test.errExpected {
//				require.Errorf(t, err, "Should have gotten an error when reading %s", test.dir)
//			} else {
//				require.NoError(t, err)
//				require.Len(t, entries, 1)
//				entry := entries[0]
//				require.True(t, entry.IsDir())
//				require.Equal(t, "1", entry.Name())
//			}
//		})
//	}
//}

func TestLookupUsingTransferRequestPath(t *testing.T) {
	tc := newTestCase(t, &fsTestOptions{})
	require.NotNil(t, tc)

	var tests = []struct {
		name        string
		path        string
		errExpected bool
	}{
		{name: "Check that root exists for transfer request", path: tc.makeTransferRequestPath(""), errExpected: false},
		{name: "Check that root exists for transfer request", path: tc.makeTransferRequestPath("/does-not-exist"), errExpected: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			finfo, err := os.Stat(test.path)
			if test.errExpected {
				require.Errorf(t, err, "Expected err for path %s", test.path)
			} else {
				require.NoErrorf(t, err, "Expected no error for path %s, got %s", test.path, err)
				require.Truef(t, finfo.IsDir(), "Expected %s to be a dir", test.path)
			}
		})
	}
}

func TestLookup(t *testing.T) {
	// newTestCase will create a single project id 1, with a single user with id 1.
	// Lookup will look for all parent paths and a single transfer request. We are
	//going to check that look up is working by doing a stat on the transfer request.
	tc := newTestCase(t, &fsTestOptions{})
	require.NotNil(t, tc)

	var tests = []struct {
		name        string
		path        string
		errExpected bool
	}{
		{name: "Check that transfer exists", path: tc.makeTransferRequestPath(""), errExpected: false},
		{name: "Check that transfer does not exist", path: filepath.Join(tc.mntDir, "no-such-transfer"), errExpected: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			finfo, err := os.Stat(test.path)
			if test.errExpected {
				require.Errorf(t, err, "Expected err for path %s", test.path)
			} else {
				require.NoErrorf(t, err, "Expected no error for path %s, got %s", test.path, err)
				require.Truef(t, finfo.IsDir(), "Expected %s to be a dir", test.path)
			}
		})
	}
}

func TestMkdirSamePathTwice(t *testing.T) {
	tc := newTestCase(t, &fsTestOptions{})
	require.NotNil(t, tc)

	path := tc.makeTransferRequestPath("dir1")
	err := os.Mkdir(path, 0755)
	require.NoError(t, err)

	err = os.Mkdir(path, 0755)
	fmt.Printf("second mkdir err = %s\n", err)
}

func TestMkdir(t *testing.T) {
	tc := newTestCase(t, &fsTestOptions{})
	require.NotNil(t, tc)

	var tests = []struct {
		name        string
		path        string
		errExpected bool
	}{
		{name: "Create directory in existing project", path: tc.makeTransferRequestPath("dir1"), errExpected: false},
		{name: "Create directory off of dir1 should pass", path: tc.makeTransferRequestPath("dir1/dir11"), errExpected: false},
		{name: "Create directory in project that does not exist", path: filepath.Join(tc.mntDir, "no-such-transfer", "dir1"), errExpected: true},
		{name: "Create directory where parent does not exist should fail", path: tc.makeTransferRequestPath("dir2/dir3"), errExpected: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := os.Mkdir(test.path, 0755)
			if test.errExpected {
				require.Errorf(t, err, "Expected mkdir to fail for path %s", test.path)
			} else {
				require.NoErrorf(t, err, "Expected mkdir to succeed, got error %s for path %s", err, test.path)
				parent := filepath.Dir(test.path)
				createdDir := filepath.Base(test.path)
				entries, err := os.ReadDir(parent)
				require.NoErrorf(t, err, "Expected to read parent dir, got error %s for path %s", err, parent)
				require.Len(t, entries, 1)
				entry := entries[0]
				require.True(t, entry.IsDir())
				require.Equal(t, createdDir, entry.Name())
			}
		})
	}
}

func TestCreate(t *testing.T) {
	tc := newTestCase(t, &fsTestOptions{})
	require.NotNil(t, tc)

	var tests = []struct {
		name        string
		path        string
		projectID   int
		projectPath string
		errExpected bool
	}{
		{
			name:        "Can create file in existing transfer",
			path:        tc.makeTransferRequestPath("create.txt"),
			projectPath: "/create.txt",
			projectID:   1,
			errExpected: false,
		},
		{
			name:        "Should not create a file when transfer path is invalid",
			path:        filepath.Join(tc.mntDir, "no-such-transfer", "fail.txt"),
			projectPath: "/fail.txt",
			projectID:   1,
			errExpected: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fh, err := os.Create(test.path)

			if test.errExpected {
				require.Errorf(t, err, "Expected error for path %s", test.path)
			} else {
				require.NoErrorf(t, err, "Expected no error, got %s for path %s", err, test.path)

				numBytes, err := io.WriteString(fh, test.path)
				require.NoError(t, fh.Close())

				require.Equalf(t, numBytes, len(test.path), "Wrong length expected %d, got %d", numBytes, len(test.path))
				// Assume all paths are written to the root
				f, err := tc.stors.FileStor.GetFileByPath(test.projectID, test.projectPath)
				require.NoErrorf(t, err, "Failed getting file")
				require.True(t, f.Current)
				hasher := md5.New()
				_, _ = io.Copy(hasher, strings.NewReader(test.path))
				checksum := fmt.Sprintf("%x", hasher.Sum(nil))
				require.Equal(t, checksum, f.Checksum)
				require.Equal(t, len(test.path), int(f.Size))
				require.NotEmpty(t, f.MimeType)
			}
		})
	}
}

func TestHashIsCorrectlyComputed(t *testing.T) {
	tc := newTestCase(t, &fsTestOptions{})
	require.NotNil(t, tc)
	fpath := tc.makeTransferRequestPath("create.txt")

	// First write to a brand new file
	fh, err := os.Create(fpath)
	require.NoErrorf(t, err, "Unexpected error on os.Create(%s): %s", fpath, err)
	str := "hello world"
	numBytes, err := io.WriteString(fh, str)
	require.NoError(t, fh.Close())
	require.Equalf(t, numBytes, len(str), "Wrong length expected %d, got %d", numBytes, len(str))
	hasher := md5.New()
	_, _ = io.Copy(hasher, strings.NewReader(str))
	checksum := fmt.Sprintf("%x", hasher.Sum(nil))
	f, err := tc.stors.FileStor.GetFileByPath(tc.proj.ID, "/create.txt")
	require.NoErrorf(t, err, "Failed getting file")
	require.True(t, f.Current)
	require.Equal(t, checksum, f.Checksum)

	// Ok, now lets append to the file, and check that the checksum is correct
	fh, err = os.OpenFile(fpath, os.O_RDWR|os.O_APPEND, 0755)
	require.NoError(t, err)
	_, err = io.WriteString(fh, "world")
	require.NoError(t, err)
	require.NoError(t, fh.Close())
	hasher = md5.New()
	_, _ = io.Copy(hasher, strings.NewReader(fmt.Sprintf("%s%s", str, "world")))
	checksum = fmt.Sprintf("%x", hasher.Sum(nil))
	f, err = tc.stors.FileStor.GetFileByPath(tc.proj.ID, "/create.txt")

	require.NoErrorf(t, err, "Failed getting file")
	require.True(t, f.Current)
	require.Equal(t, checksum, f.Checksum)

	// Finally lets open the file for writing, thus destroying its contents and writing
	// new contents, and check that the hash gets set correctly.
	fh, err = os.OpenFile(fpath, os.O_RDWR, 0755)
	require.NoError(t, err)
	_, err = io.WriteString(fh, "world")
	require.NoError(t, err)
	require.NoError(t, fh.Close())
	hasher = md5.New()
	_, _ = io.Copy(hasher, strings.NewReader("world"))
	checksum = fmt.Sprintf("%x", hasher.Sum(nil))
	f, err = tc.stors.FileStor.GetFileByPath(tc.proj.ID, "/create.txt")
	require.NoErrorf(t, err, "Failed getting file")
	require.True(t, f.Current)
	require.Equal(t, checksum, f.Checksum)
}

func TestOpen(t *testing.T) {
	tc := newTestCase(t, &fsTestOptions{})
	require.NotNil(t, tc)

	// Write then read to make sure we get the same results
	path := tc.makeTransferRequestPath("readwrite.txt")

	fh, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0755)
	require.NoErrorf(t, err, "Unexpected error on open %s, for path %s", err, path)
	what := "readwrite"
	n, err := io.WriteString(fh, what)
	require.NoErrorf(t, err, "Got unexpected error on write: %s", err)
	require.Equal(t, len(what), n)
	require.NoError(t, fh.Close())
	f, err := tc.stors.FileStor.GetFileByPath(1, "/readwrite.txt")
	require.NoErrorf(t, err, "Couldn't get database file entry: %s", err)

	// Reopen and make sure we get back what was written
	fh, err = os.OpenFile(path, os.O_RDONLY, 0755)
	require.NoErrorf(t, err, "Unexpected error on open %s, for path %s", err, path)
	contents := make([]byte, 1024)
	n, err = fh.Read(contents)
	require.NoErrorf(t, err, "Got error on read %s", err)
	require.Equal(t, len(what), n)
	require.Equal(t, what, string(contents[:n]))
	require.NoError(t, fh.Close())
	f2, err := tc.stors.FileStor.GetFileByPath(1, "/readwrite.txt")
	require.NoErrorf(t, err, "Couldn't get database file entry: %s", err)

	// At this point the database ids should be the same
	require.Equal(t, f.ID, f2.ID)
}

func TestFileTruncation(t *testing.T) {
	tc := newTestCase(t, &fsTestOptions{})
	require.NotNil(t, tc)

	path := tc.makeTransferRequestPath("trunctest.txt")

	// Test Open with O_TRUNC
	fh, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0755)
	require.NoErrorf(t, err, "Got error opening for truncate: %s", err)

	what := "will truncate content"
	n, err := io.WriteString(fh, what)
	require.NoErrorf(t, err, "Got error on io.WriteString: %s", err)
	require.Equal(t, len(what), n)
	err = fh.Close()
	require.NoError(t, err)

	fh2, err := os.OpenFile(path, os.O_RDWR|os.O_TRUNC, 0755)
	require.NoErrorf(t, err, "Got error opening for truncate: %s", err)
	what = "Truncated!"
	n, err = io.WriteString(fh2, what)
	require.NoErrorf(t, err, "Got error on io.WriteString: %s", err)
	require.Equal(t, len(what), n)
	err = fh2.Close()
	require.NoError(t, err)

	// Test Using FTruncate
	fh, err = os.OpenFile(path, os.O_RDWR, 0755)
	require.NoError(t, err)
	fd := fh.Fd()
	err = syscall.Ftruncate(int(fd), 0)
	require.NoError(t, err)
	st := syscall.Stat_t{}
	err = syscall.Fstat(int(fd), &st)
	require.NoError(t, err)
	require.Equal(t, int64(0), st.Size)
	err = fh.Close()
	require.NoError(t, err)
}

func TestStatfs(t *testing.T) {
	tc := newTestCase(t, &fsTestOptions{})
	require.NotNil(t, tc)

	st := syscall.Statfs_t{}
	err := syscall.Statfs("/tmp/mnt/mcfs", &st)
	require.NoError(t, err)
}

func TestStat(t *testing.T) {
	tc := newTestCase(t, &fsTestOptions{})
	require.NotNil(t, tc)

	path := tc.makeTransferRequestPath("file.txt")
	fh, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0755)
	require.NoErrorf(t, err, "Got error opening for truncate: %s", err)

	what := "will truncate content"
	n, err := io.WriteString(fh, what)
	require.NoErrorf(t, err, "Got error on io.WriteString: %s", err)
	require.Equal(t, len(what), n)
	err = fh.Close()
	require.NoError(t, err)

	finfo, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, int64(n), finfo.Size())
}

func TestStableFileInodes(t *testing.T) {
	tc := newStableInodeTestCase(t)
	require.NotNil(t, tc)

	tests := []struct {
		name    string
		content string
	}{
		{name: "empty.txt"},
		{name: "populated.txt", content: "stable inode contents"},
	}

	seenInodes := make(map[uint64]string)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := tc.makeTransferRequestPath(test.name)
			fh, err := os.Create(path)
			require.NoError(t, err)

			createdInfo, err := fh.Stat()
			require.NoError(t, err)
			createdInode := inodeFromFileInfo(t, createdInfo)
			if test.content != "" {
				n, err := io.WriteString(fh, test.content)
				require.NoError(t, err)
				require.Equal(t, len(test.content), n)
			}
			require.NoError(t, fh.Close())

			file, err := tc.stors.FileStor.GetFileByPath(tc.proj.ID, "/"+test.name)
			require.NoError(t, err)
			require.Positive(t, file.ID)
			require.NotContains(t, seenInodes, createdInode)
			seenInodes[createdInode] = test.name

			statInfo, err := os.Stat(path)
			require.NoError(t, err)
			require.Equal(t, createdInode, inodeFromFileInfo(t, statInfo))

			for i := 0; i < 3; i++ {
				reopened, err := os.Open(path)
				require.NoError(t, err)
				reopenedInfo, err := reopened.Stat()
				require.NoError(t, err)
				require.Equal(t, createdInode, inodeFromFileInfo(t, reopenedInfo))
				require.NoError(t, reopened.Close())
			}
		})
	}
}

func TestStableDirectoryInodes(t *testing.T) {
	tc := newStableInodeTestCase(t)
	require.NotNil(t, tc)

	rootPath := tc.makeTransferRequestPath("")
	for _, name := range []string{"first", "second", filepath.Join("first", "nested")} {
		err := os.Mkdir(filepath.Join(tc.makeTransferRequestPath(""), name), 0755)
		require.NoError(t, err)
	}

	seenInodes := make(map[uint64]string)
	for _, entry := range []struct {
		name        string
		projectPath string
	}{
		{name: "first", projectPath: "/first"},
		{name: "second", projectPath: "/second"},
		{name: "nested", projectPath: "/first/nested"},
	} {
		entry := entry
		t.Run(entry.name, func(t *testing.T) {
			file, err := tc.stors.FileStor.GetFileByPath(tc.proj.ID, entry.projectPath)
			require.NoError(t, err)
			require.Positive(t, file.ID)

			path := filepath.Join(rootPath, entry.projectPath)
			inode := assertStableDirectoryInode(t, path, 0)
			require.NotContains(t, seenInodes, inode, "%s inode collides with %s", entry.name, seenInodes[inode])
			seenInodes[inode] = entry.name
		})
	}

	t.Run("transfer root", func(t *testing.T) {
		rootInode := assertStableDirectoryInode(t, rootPath, 0)
		require.NotContains(t, seenInodes, rootInode, "transfer root inode collides with %s", seenInodes[rootInode])
	})
}

func newStableInodeTestCase(t *testing.T) *fsTestCase {
	t.Helper()
	testDir := t.TempDir()
	return newTestCase(t, &fsTestOptions{
		mcfsDir: filepath.Join(testDir, "mcfs"),
		mntDir:  filepath.Join(testDir, "mnt"),
	})
}

func inodeFromFileInfo(t *testing.T, info os.FileInfo) uint64 {
	t.Helper()
	stat, ok := info.Sys().(*syscall.Stat_t)
	require.True(t, ok, "FileInfo.Sys() did not return *syscall.Stat_t")
	require.NotZero(t, stat.Ino)
	return stat.Ino
}

func assertStableDirectoryInode(t *testing.T, path string, expected uint64) uint64 {
	t.Helper()
	var inode uint64
	for i := 0; i < 3; i++ {
		info, err := os.Stat(path)
		require.NoError(t, err)
		currentInode := inodeFromFileInfo(t, info)
		if i == 0 {
			inode = currentInode
			if expected != 0 {
				require.Equal(t, expected, inode)
			}
		} else {
			require.Equal(t, inode, currentInode)
		}

		dir, err := os.Open(path)
		require.NoError(t, err)
		require.NoError(t, dir.Close())

		info, err = os.Stat(path)
		require.NoError(t, err)
		require.Equal(t, inode, inodeFromFileInfo(t, info))
	}
	return inode
}

func TestParallelReadWrite(t *testing.T) {
	var lines = [3]string{"abc", "def", "ghi"}
	expected := "abcdefghi"

	tc := newTestCase(t, &fsTestOptions{})
	require.NotNil(t, tc)

	var wg sync.WaitGroup

	fn := func(testNumber int) {
		defer wg.Done()
		path := tc.makeTransferRequestPath(fmt.Sprintf("file%d.txt", testNumber))
		fh, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0755)
		assert.NoError(t, err)
		for _, line := range lines {
			n, err := io.WriteString(fh, line)
			assert.NoError(t, err)
			assert.Equal(t, n, len(line))
		}
		n, err := io.WriteString(fh, path)
		assert.NoError(t, err)
		assert.Equal(t, n, len(path))
		err = fh.Close()
		assert.NoError(t, err)
		fh, err = os.OpenFile(path, os.O_RDONLY, 0755)
		assert.NoError(t, err)
		contents, err := os.ReadFile(path)
		assert.NoError(t, err)
		texpected := expected + path
		assert.Equal(t, texpected, string(contents))
		assert.NoError(t, fh.Close())
	}

	for i := 0; i < 200; i++ {
		testNumber := i
		wg.Add(1)
		go fn(testNumber)
	}
	wg.Wait()
}

func TestParallelMkdirSameUser(t *testing.T) {
	tc := newTestCase(t, &fsTestOptions{})
	require.NotNil(t, tc)

	dirToCreate := tc.makeTransferRequestPath("dir1")
	var wg sync.WaitGroup
	fn := func() {
		defer wg.Done()
		if err := os.Mkdir(dirToCreate, 0755); err != nil {
			assert.True(t, errors.Is(err, os.ErrExist))
		}
	}
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go fn()
	}
	wg.Wait()

	var count int64
	err := tc.db.Model(&mcmodel.File{}).Where("name", "dir1").Count(&count).Error
	require.NoError(t, err)
	require.Equal(t, int64(1), count)
}

func TestParallelMkdirDifferentUser(t *testing.T) {
	tc := newTestCase(t, &fsTestOptions{})
	require.NotNil(t, tc)

	// Create a second transfer request and user, so we can do
	// multiple mkdirs across the users
	var err error
	user := &mcmodel.User{Email: "user2@test.com"}
	user, err = tc.stors.UserStor.CreateUser(user)
	require.NoError(t, err)

	err = tc.stors.ProjectStor.AddMemberToProject(tc.proj, user)
	require.NoError(t, err)

	transferRequest := &mcmodel.TransferRequest{
		ProjectID: tc.proj.ID,
		OwnerID:   user.ID,
		State:     "open",
	}

	transferRequest, err = tc.stors.TransferRequestStor.CreateTransferRequest(transferRequest)
	require.NoError(t, err)

	globusTransfer := &mcmodel.GlobusTransfer{
		ProjectID:         tc.proj.ID,
		State:             "open",
		OwnerID:           user.ID,
		TransferRequestID: transferRequest.ID,
	}

	_, err = tc.stors.GlobusTransferStor.CreateGlobusTransfer(globusTransfer)
	require.NoError(t, err)

	// Now run the test

	var wg sync.WaitGroup
	fnUser1 := func() {
		defer wg.Done()
		dirToCreate := tc.makeTransferRequestPath("dir1")
		if err := os.Mkdir(dirToCreate, 0755); err != nil {
			assert.True(t, errors.Is(err, os.ErrExist))
		}
	}

	fnUser2 := func() {
		defer wg.Done()
		dirToCreate := filepath.Join(tc.mntDir, transferRequest.UUID, "dir1")
		if err := os.Mkdir(dirToCreate, 0755); err != nil {
			assert.True(t, errors.Is(err, os.ErrExist))
		}
	}

	for i := 0; i < 100; i++ {
		// Add to waitgroup twice, once for each func
		wg.Add(2)
		go fnUser1()
		go fnUser2()
	}
	wg.Wait()

	dirToCreateUser1 := tc.makeTransferRequestPath("dir1")
	dirToCreateUser2 := filepath.Join(tc.mntDir, transferRequest.UUID, "dir1")
	infoUser1, err := os.Stat(dirToCreateUser1)
	require.NoError(t, err)
	infoUser2, err := os.Stat(dirToCreateUser2)
	require.NoError(t, err)
	require.NotEqual(t, inodeFromFileInfo(t, infoUser1), inodeFromFileInfo(t, infoUser2))

	var count int64
	err = tc.db.Model(&mcmodel.File{}).Where("name", "dir1").Count(&count).Error
	require.NoError(t, err)
	require.Equal(t, int64(1), count)
}

func TestActivityCounterIsIncrementedOnReadsAndWrites(t *testing.T) {
	tc := newTestCase(t, &fsTestOptions{})
	require.NotNil(t, tc)

	// Test that write will increment the activity counter
	path := tc.makeTransferRequestPath("file.txt")
	fh, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0755)
	require.NoErrorf(t, err, "Got error opening for truncate: %s", err)
	defer fh.Close()

	_, err = io.WriteString(fh, "hello ")
	require.NoError(t, err)

	// Stored by transfer request path
	activityCounter := tc.factory.activityCounterMonitor.GetActivityCounter(tc.transferRequest.UUID)
	require.NotNil(t, activityCounter)

	count := activityCounter.GetActivityCount()
	require.Equal(t, uint64(1), count)

	_, _ = io.WriteString(fh, "world")
	count = activityCounter.GetActivityCount()
	require.Equal(t, uint64(2), count)
	require.NoError(t, fh.Close())

	_, err = os.ReadFile(path)
	require.NoErrorf(t, err, "Got error opening for truncate: %s", err)
	count = activityCounter.GetActivityCount()
	require.Equal(t, uint64(3), count)
}

func TestFileOpenAppend(t *testing.T) {
	tc := newTestCase(t, &fsTestOptions{})
	require.NotNil(t, tc)

	// Test that write will increment the activity counter
	path := tc.makeTransferRequestPath("file.txt")
	fh, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0755)
	require.NoErrorf(t, err, "Got error opening for truncate: %s", err)

	_, err = io.WriteString(fh, "hello")
	require.NoError(t, err)
	require.NoError(t, fh.Close())

	fh, err = os.OpenFile(path, os.O_RDWR|os.O_APPEND, 0755)
	require.NoError(t, err)
	_, err = io.WriteString(fh, "world")
	require.NoError(t, err)
	require.NoError(t, fh.Close())

	fh, err = os.OpenFile(path, os.O_RDONLY, 0755)
	require.NoError(t, err)
	contents, err := io.ReadAll(fh)
	require.NoError(t, err)
	require.NoError(t, fh.Close())
	require.Equal(t, "helloworld", string(contents))
}

func TestFileSeek(t *testing.T) {
	//t.Skip()
	tc := newTestCase(t, &fsTestOptions{})
	require.NotNil(t, tc)

	path := tc.makeTransferRequestPath("file.txt")
	fh, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0755)
	require.NoErrorf(t, err, "Got error opening for truncate: %s", err)

	_, err = io.WriteString(fh, "hello")
	require.NoError(t, err)
	offset, err := fh.Seek(0, 0)
	require.NoError(t, err)
	require.Equal(t, int64(0), offset)
	_, err = io.WriteString(fh, "world")
	require.NoError(t, err)
	err = fh.Close()
	require.NoError(t, err)

	contents, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "world", string(contents))
}

func TestMonitorHandlesInactivityDeadline(t *testing.T) {
	t.Skip()
	// Test the function to determine if inactivity time has passed
	tc := newTestCase(t, &fsTestOptions{})
	require.NotNil(t, tc)

	// Test that write will increment the activity counter
	path := "/tmp/mnt/mcfs/1/1/file.txt"
	fh, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0755)
	require.NoErrorf(t, err, "Got error opening for truncate: %s", err)
	require.NoError(t, fh.Close())

	//time.Sleep(time.Second * 4)
	//// Check if expired by seeing if time is ahead of write by seconds
	//now := time.Now()
	//
	//activityCounter, found := tc.factory.activityCounterFactory.activityCounters["/1/1"]
	//require.True(t, found)
	//
	//require.True(t, now.After(activityCounter.LastChanged))

}
