// 课程服务API

// 课程基本信息接口
export interface Course {
  id: number;
  title: string;
  description: string;
  category: string;
  level: string;
  duration: string;
  created_at: string;
  updated_at: string;
}

// 课程章节接口
export interface CourseChapter {
  id: number;
  course_id: number;
  title: string;
  order: number;
  content: string;
  created_at: string;
  updated_at: string;
}

// 课程练习接口
export interface CourseExercise {
  id: number;
  chapter_id: number;
  title: string;
  description: string;
  difficulty: string;
  solution: string;
  created_at: string;
  updated_at: string;
}

// 获取课程列表
export const getCourses = async (): Promise<Course[]> => {
  const response = await fetch('/api/course/courses');
  if (!response.ok) {
    throw new Error('获取课程列表失败');
  }
  return response.json();
};

// 获取课程详情
export const getCourse = async (id: number): Promise<Course> => {
  const response = await fetch(`/api/course/courses/${id}`);
  if (!response.ok) {
    throw new Error('获取课程详情失败');
  }
  return response.json();
};

// 获取课程章节
export const getCourseChapters = async (courseId: number): Promise<CourseChapter[]> => {
  const response = await fetch(`/api/course/courses/${courseId}/chapters`);
  if (!response.ok) {
    throw new Error('获取课程章节失败');
  }
  return response.json();
};

// 获取章节详情
export const getChapter = async (id: number): Promise<CourseChapter> => {
  const response = await fetch(`/api/course/chapters/${id}`);
  if (!response.ok) {
    throw new Error('获取章节详情失败');
  }
  return response.json();
};

// 获取章节练习
export const getChapterExercises = async (chapterId: number): Promise<CourseExercise[]> => {
  const response = await fetch(`/api/course/chapters/${chapterId}/exercises`);
  if (!response.ok) {
    throw new Error('获取章节练习失败');
  }
  return response.json();
};

// 获取练习详情
export const getExercise = async (id: number): Promise<CourseExercise> => {
  const response = await fetch(`/api/course/exercises/${id}`);
  if (!response.ok) {
    throw new Error('获取练习详情失败');
  }
  return response.json();
};
